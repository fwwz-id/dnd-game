// Everything that must survive a restart, in one SQLite file.
import { DatabaseSync } from 'node:sqlite';
import { mkdirSync } from 'node:fs';
import { dirname } from 'node:path';

export function openStore(file) {
  if (file !== ':memory:') mkdirSync(dirname(file), { recursive: true });
  const db = new DatabaseSync(file);
  db.exec(`PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON; PRAGMA busy_timeout=3000;
    CREATE TABLE IF NOT EXISTS users (id TEXT PRIMARY KEY, name TEXT NOT NULL UNIQUE COLLATE NOCASE, pass TEXT NOT NULL, created INTEGER NOT NULL);
    CREATE TABLE IF NOT EXISTS sessions (token TEXT PRIMARY KEY, user TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE, expires INTEGER NOT NULL);
    CREATE TABLE IF NOT EXISTS heroes (id TEXT PRIMARY KEY, user TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE, data TEXT NOT NULL, updated INTEGER NOT NULL);
    CREATE TABLE IF NOT EXISTS adventures (id TEXT PRIMARY KEY, user TEXT NOT NULL, data TEXT NOT NULL, created INTEGER NOT NULL);
    CREATE TABLE IF NOT EXISTS games (code TEXT PRIMARY KEY, data TEXT NOT NULL, updated INTEGER NOT NULL);
    CREATE TABLE IF NOT EXISTS seats (code TEXT NOT NULL REFERENCES games(code) ON DELETE CASCADE, user TEXT NOT NULL, PRIMARY KEY (code, user));`);
  const cache = new Map(), q = sql => { if (!cache.has(sql)) cache.set(sql, db.prepare(sql)); return cache.get(sql); };
  const J = r => r && JSON.parse(r.data);
  return {
    db,
    addUser: (id, name, pass) => q('INSERT INTO users VALUES (?,?,?,?)').run(id, name, pass, Date.now()),
    userByName: name => q('SELECT * FROM users WHERE name=?').get(name),
    addSession: (token, user, expires) => { q('DELETE FROM sessions WHERE expires<?').run(Date.now()); q('INSERT INTO sessions VALUES (?,?,?)').run(token, user, expires); },
    userBySession: token => q('SELECT u.id, u.name FROM sessions s JOIN users u ON u.id=s.user WHERE s.token=? AND s.expires>?').get(token, Date.now()),
    dropSession: token => q('DELETE FROM sessions WHERE token=?').run(token),
    heroes: user => q('SELECT data FROM heroes WHERE user=? ORDER BY updated DESC').all(user).map(J),
    hero: (user, id) => J(q('SELECT data FROM heroes WHERE id=? AND user=?').get(id, user)),
    saveHero: (user, h) => q('INSERT INTO heroes VALUES (?,?,?,?) ON CONFLICT(id) DO UPDATE SET data=excluded.data, updated=excluded.updated WHERE user=excluded.user').run(h.id, user, JSON.stringify(h), Date.now()),
    dropHero: (user, id) => q('DELETE FROM heroes WHERE id=? AND user=?').run(id, user),
    adventures: () => q('SELECT data FROM adventures ORDER BY created DESC LIMIT 60').all().map(J),
    addAdventure: (user, a) => q('INSERT INTO adventures VALUES (?,?,?,?)').run(a.id, user, JSON.stringify(a), Date.now()),
    game: code => J(q('SELECT data FROM games WHERE code=?').get(code)),
    saveGame: g => q('INSERT INTO games VALUES (?,?,?) ON CONFLICT(code) DO UPDATE SET data=excluded.data, updated=excluded.updated').run(g.code, JSON.stringify(g), Date.now()),
    seat: (code, user) => q('INSERT OR IGNORE INTO seats VALUES (?,?)').run(code, user),
    unseat: (code, user) => { q('DELETE FROM seats WHERE code=? AND user=?').run(code, user); if (!q('SELECT 1 FROM seats WHERE code=?').get(code)) q('DELETE FROM games WHERE code=?').run(code); },
    gamesOf: user => q('SELECT g.data FROM games g JOIN seats s ON s.code=g.code WHERE s.user=? ORDER BY g.updated DESC LIMIT 30').all(user).map(J),
  };
}
