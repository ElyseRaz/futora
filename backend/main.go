package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type server struct {
	db          *sql.DB
	provider    *footballData
	openLiga    *openLigaDB
	apiFootball *apiFootballCom
}

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS provider_cache (
			cache_key TEXT PRIMARY KEY,
			payload JSONB NOT NULL,
			fetched_at TIMESTAMPTZ NOT NULL
		)`); err != nil {
		log.Fatalf("prepare provider cache: %v", err)
	}

	provider := newFootballData(db, os.Getenv("FOOTBALL_DATA_API_TOKEN"))
	apiFootball := newAPIFootballCom(db, os.Getenv("APIFOOTBALL_API_KEY"))
	if apiFootball == nil {
		log.Printf("APIfootball.com goal enrichment disabled: APIFOOTBALL_API_KEY is not configured")
	}
	api := &server{db: db, provider: provider, openLiga: newOpenLigaDB(db), apiFootball: apiFootball}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", api.health)
	mux.HandleFunc("GET /api/v1/matches", api.listMatches)
	mux.HandleFunc("GET /api/v1/matches/{id}", api.getMatchDetails)
	mux.HandleFunc("GET /api/v1/live", api.listLiveMatches)
	mux.HandleFunc("GET /api/v1/results", api.listResults)
	mux.HandleFunc("GET /api/v1/standings", api.listStandings)
	mux.HandleFunc("GET /api/v1/leagues", api.listLeagues)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	handler := cors(mux, os.Getenv("ALLOWED_ORIGIN"))
	log.Printf("football API listening on :%s", port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("serve HTTP: %v", err)
	}
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.db.PingContext(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func cors(next http.Handler, allowedOrigin string) http.Handler {
	if allowedOrigin == "" {
		allowedOrigin = "*"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Expose-Headers", "X-Data-Stale")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
