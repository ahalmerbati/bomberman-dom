package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"bomberman-dom/game"
	"bomberman-dom/hub"
	"bomberman-dom/model"
)

// Compile-time check: if the game stops matching the hub contract, the build
// fails here instead of at runtime.
var _ hub.Engine = (*game.Game)(nil)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	cfg := hub.DefaultConfig()
	if origins := os.Getenv("ALLOWED_ORIGINS"); origins != "" {
		cfg.AllowedOrigins = strings.Split(origins, ",")
	}

	room := hub.New(cfg, func(players []model.PlayerInfo) hub.Engine {
		return game.New(players)
	})

	mux := http.NewServeMux()
	mux.Handle("/ws", room)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/debug/stats", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(room.Stats())
	})
	clientDir := envOr("CLIENT_DIR", "../client")
	mux.Handle("/", http.FileServer(http.Dir(clientDir)))

	srv := &http.Server{Addr: envOr("ADDR", ":8080"), Handler: mux}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("listening on http://localhost%s (client dir: %s)", srv.Addr, clientDir)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Print("shutting down")
	room.Close()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}