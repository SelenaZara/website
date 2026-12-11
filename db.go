package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var db *sql.DB // nil when DATABASE_URL is not set (the site then uses sample data)

var schema = []string{
	`CREATE TABLE IF NOT EXISTS projects (
		id         SERIAL PRIMARY KEY,
		title      TEXT NOT NULL,
		summary    TEXT NOT NULL DEFAULT '',
		category   TEXT NOT NULL,
		tags       TEXT NOT NULL DEFAULT '',
		url        TEXT NOT NULL DEFAULT '',
		featured   BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`,
	`CREATE INDEX IF NOT EXISTS projects_category_idx ON projects(category)`,
	`CREATE TABLE IF NOT EXISTS visits_daily (
		day   DATE PRIMARY KEY,
		count BIGINT NOT NULL DEFAULT 0
	)`,
	`CREATE TABLE IF NOT EXISTS visitors_online (
		visitor_id TEXT PRIMARY KEY,
		last_seen  TIMESTAMPTZ NOT NULL
	)`,
}

func initDB() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Println("DATABASE_URL not set: using sample data, visitor counter off")
		return
	}
	d, err := sql.Open("pgx", url)
	if err != nil {
		log.Fatal("open db: ", err)
	}
	d.SetMaxOpenConns(5)
	d.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second) // Neon may need to wake up
	defer cancel()
	if err := d.PingContext(ctx); err != nil {
		log.Fatal("ping db: ", err)
	}
	for _, stmt := range schema {
		if _, err := d.ExecContext(ctx, stmt); err != nil {
			log.Fatal("migrate: ", err)
		}
	}
	db = d
	log.Println("database ready")

	if os.Getenv("SEED") == "1" {
		seedProjects(ctx)
	}
}

// seedProjects inserts the sample projects once (only if the table is empty).
func seedProjects(ctx context.Context) {
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects`).Scan(&n); err != nil || n > 0 {
		return
	}
	for _, p := range sampleProjects {
		_, err := db.ExecContext(ctx,
			`INSERT INTO projects (title, summary, category, tags, url, featured, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			p.Title, p.Summary, p.Category, strings.Join(p.Tags, ","), p.URL, p.Featured, p.CreatedAt)
		if err != nil {
			log.Println("seed:", err)
		}
	}
	log.Println("seeded sample projects")
}

func dbProjects() ([]Project, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := db.QueryContext(ctx,
		`SELECT id, title, summary, category, tags, url, featured, created_at FROM projects ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Project
	for rows.Next() {
		var p Project
		var tags string
		if err := rows.Scan(&p.ID, &p.Title, &p.Summary, &p.Category, &tags, &p.URL, &p.Featured, &p.CreatedAt); err != nil {
			return nil, err
		}
		for _, t := range strings.Split(tags, ",") {
			if t = strings.TrimSpace(t); t != "" {
				p.Tags = append(p.Tags, t)
			}
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// allProjects returns DB projects, or the sample list when there is no database.
func allProjects() []Project {
	if db == nil {
		return sampleProjects
	}
	ps, err := dbProjects()
	if err != nil {
		log.Println("load projects:", err)
		return nil
	}
	return ps
}
