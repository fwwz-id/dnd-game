package main

import (
	"database/sql"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"time"

	"github.com/fwwz-id/dnd-game/game"
	_ "modernc.org/sqlite"
)

// store keeps everything that must survive a restart, in one SQLite file.
type store struct{ db *sql.DB }

const tables = `
CREATE TABLE IF NOT EXISTS users (id TEXT PRIMARY KEY, name TEXT NOT NULL UNIQUE COLLATE NOCASE, salt BLOB NOT NULL, pass BLOB NOT NULL);
CREATE TABLE IF NOT EXISTS sessions (token TEXT PRIMARY KEY, user TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE, expires INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS heroes (id TEXT PRIMARY KEY, user TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE, data TEXT NOT NULL, updated INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS adventures (id TEXT PRIMARY KEY, data TEXT NOT NULL, created INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS games (code TEXT PRIMARY KEY, data TEXT NOT NULL, updated INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS seats (code TEXT NOT NULL REFERENCES games(code) ON DELETE CASCADE, user TEXT NOT NULL, PRIMARY KEY (code, user));`

func openStore(file string) (*store, error) {
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+file+"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(3000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite writes one at a time anyway
	_, err = db.Exec(tables)
	return &store{db}, err
}

type user struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s *store) exec(query string, args ...any) error {
	_, err := s.db.Exec(query, args...)
	return err
}

// load reads the JSON documents a query returns.
func load[T any](s *store, query string, args ...any) ([]*T, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*T
	for rows.Next() {
		var data []byte
		v := new(T)
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, v); err != nil {
			return nil, err
		}
		if g, ok := any(v).(*game.Game); ok {
			if err := g.Loaded(data); err != nil {
				return nil, err
			}
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// first is load for a single document, or notFound.
func first[T any](notFound error, s *store, query string, args ...any) (*T, error) {
	list, err := load[T](s, query, args...)
	if err == nil && len(list) == 0 {
		err = notFound
	}
	if err != nil {
		return nil, err
	}
	return list[0], nil
}

func (s *store) userBySession(token string) (u user, err error) {
	err = s.db.QueryRow("SELECT u.id, u.name FROM sessions s JOIN users u ON u.id=s.user WHERE s.token=? AND s.expires>?", token, time.Now().Unix()).Scan(&u.ID, &u.Name)
	return u, err
}

func (s *store) heroes(user string) ([]*game.Hero, error) {
	list, err := load[game.Hero](s, "SELECT data FROM heroes WHERE user=? ORDER BY updated DESC", user)
	for _, h := range list {
		h.Outfit()
	}
	return list, err
}

func (s *store) hero(user, id string) (*game.Hero, error) {
	h, err := first[game.Hero](fail(400, "Choose a hero."), s, "SELECT data FROM heroes WHERE id=? AND user=?", id, user)
	if err == nil {
		h.Outfit()
	}
	return h, err
}

func (s *store) saveHero(user string, h *game.Hero) error {
	data, _ := json.Marshal(h)
	return s.exec("UPDATE heroes SET data=? WHERE id=? AND user=?", data, h.ID, user)
}

func (s *store) addHero(user string, h *game.Hero) error {
	data, _ := json.Marshal(h)
	return s.exec("INSERT INTO heroes VALUES (?,?,?,?)", h.ID, user, data, time.Now().UnixMilli())
}

func (s *store) adventures() ([]*game.Adventure, error) {
	own, err := load[game.Adventure](s, "SELECT data FROM adventures ORDER BY created DESC LIMIT 60")
	return append(game.Adventures[:len(game.Adventures):len(game.Adventures)], own...), err
}

func (s *store) game(code string) (*game.Game, error) {
	return first[game.Game](fail(404, "No game with that code."), s, "SELECT data FROM games WHERE code=?", code)
}

func (s *store) games(user string) ([]*game.Game, error) {
	return load[game.Game](s, "SELECT g.data FROM games g JOIN seats s ON s.code=g.code WHERE s.user=? ORDER BY g.updated DESC LIMIT 30", user)
}

func (s *store) seated(code, user string) bool {
	var n int
	return s.db.QueryRow("SELECT 1 FROM seats WHERE code=? AND user=?", code, user).Scan(&n) == nil
}

// saveGame stores the game and who sits in it. With heroes set, experience and
// loot also go back to each player's roster.
func (s *store) saveGame(g *game.Game, heroes bool) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	g.Updated = time.Now().UnixMilli()
	data, err := json.Marshal(g)
	if err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT INTO games VALUES (?,?,?) ON CONFLICT(code) DO UPDATE SET data=excluded.data, updated=excluded.updated", g.Code, data, g.Updated); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM seats WHERE code=?", g.Code); err != nil {
		return err
	}
	for _, seat := range g.Everyone() {
		if _, err := tx.Exec("INSERT INTO seats VALUES (?,?)", g.Code, seat.ID); err != nil {
			return err
		}
		if !heroes {
			continue
		}
		data, err := json.Marshal(seat.Hero)
		if err != nil {
			return err
		}
		// A retired hero is not in the table any more, and stays retired.
		if _, err := tx.Exec("UPDATE heroes SET data=?, updated=? WHERE id=? AND user=?", data, g.Updated, seat.Hero.ID, seat.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}
