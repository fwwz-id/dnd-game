// Dungeon Night: a small private game server. One binary, one SQLite file.
package main

import (
	"cmp"
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

// The screens. Build them first: npm --prefix web ci && npm --prefix web run build
//
//go:embed web/dist
var web embed.FS

func main() {
	store, err := openStore(cmp.Or(os.Getenv("DB_FILE"), "data/game.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer store.db.Close()

	var ai *narrator
	if url, model := os.Getenv("NARRATOR_URL"), os.Getenv("NARRATOR_MODEL"); url != "" && model != "" {
		ai = &narrator{url: url, model: model, key: os.Getenv("NARRATOR_KEY"), pause: 1500 * time.Millisecond}
		log.Printf("Narrator: %s", model)
	} else {
		log.Print("Narrator: practice mode. Set NARRATOR_URL and NARRATOR_MODEL to use an AI, see .env.example")
	}
	if os.Getenv("INVITE_CODE") == "" {
		log.Print("Warning: no INVITE_CODE set, so anyone who finds this server can make an account")
	}
	dailyTurns, err := strconv.Atoi(cmp.Or(os.Getenv("DAILY_TURNS"), "300"))
	if err != nil {
		log.Fatal("DAILY_TURNS must be a number")
	}

	files, err := fs.Sub(web, "web/dist")
	if err != nil {
		log.Fatal(err)
	}
	a := newApp(store, ai, os.Getenv("INVITE_CODE"), dailyTurns)
	// Only this computer can connect. Caddy, on the same computer, adds https and the outside world.
	server := &http.Server{Addr: cmp.Or(os.Getenv("ADDR"), "127.0.0.1:3000"), Handler: a.routes(files), ReadHeaderTimeout: 10 * time.Second}
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go func() {
		log.Printf("Dungeon Night is open at http://%s", server.Addr)
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	<-stop.Done()

	// Let the narrator finish, so nobody loses a turn.
	close(a.closing)
	wait, done := context.WithTimeout(context.Background(), 80*time.Second)
	defer done()
	server.Shutdown(wait)
	a.turns.Wait()
}
