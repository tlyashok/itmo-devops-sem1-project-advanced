package main

import (
	"context"
	"database/sql"
	_ "embed"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	_ "github.com/lib/pq"
)

//go:embed schema.sql
var schema string

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func connect() (*sql.DB, error) {
	u := url.URL{Scheme: "postgres", Host: net.JoinHostPort(env("POSTGRES_HOST", "localhost"), env("POSTGRES_PORT", "5432")),
		User: url.UserPassword(env("POSTGRES_USER", "validator"), env("POSTGRES_PASSWORD", "val1dat0r")),
		Path: "/" + env("POSTGRES_DB", "project-sem-1"), RawQuery: "sslmode=" + url.QueryEscape(env("POSTGRES_SSLMODE", "disable"))}
	db, err := sql.Open("postgres", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if _, err = db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func routes(db *sql.DB) http.Handler {
	s := service{db}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v0/prices", s.upload)
	mux.HandleFunc("GET /api/v0/prices", s.download)
	return mux
}

func main() {
	db, err := connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	srv := http.Server{Addr: env("HTTP_ADDR", "127.0.0.1:8080"), Handler: routes(db),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 90 * time.Second, WriteTimeout: 120 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Prices API %s", srv.Addr)
	log.Print(srv.ListenAndServe())
}
