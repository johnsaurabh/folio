package main

import (
	"log"
	"net/http"
	"os"

	gql "github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/relay"
	"github.com/folio/folio/internal/graph"
	"github.com/folio/folio/internal/store"
)

func main() {
	dsn := mustEnv("DATABASE_URL")
	port := getEnv("PORT", "8080")

	s, err := store.New(dsn)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	log.Println("connected to database")

	if err := s.Migrate("migrations/001_init.sql"); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	log.Println("migrations applied")

	schema := gql.MustParseSchema(graph.Schema, &graph.Resolver{Store: s})

	mux := http.NewServeMux()
	mux.Handle("/graphql", corsMiddleware(&relay.Handler{Schema: schema}))
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	log.Printf("folio listening on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("required env var %s is not set", key)
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
