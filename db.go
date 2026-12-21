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
		slug       TEXT NOT NULL DEFAULT '',
		title      TEXT NOT NULL,
		summary    TEXT NOT NULL DEFAULT '',
		category   TEXT NOT NULL,
		tags       TEXT NOT NULL DEFAULT '',
		url        TEXT NOT NULL DEFAULT '',
		featured   BOOLEAN NOT NULL DEFAULT FALSE,
		audience   TEXT NOT NULL DEFAULT '',
		highlights TEXT NOT NULL DEFAULT '',
		image      TEXT NOT NULL DEFAULT '',
		note       TEXT NOT NULL DEFAULT '',
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`,
	// For databases created by an earlier version of this file:
	`ALTER TABLE projects ADD COLUMN IF NOT EXISTS slug       TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE projects ADD COLUMN IF NOT EXISTS audience   TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE projects ADD COLUMN IF NOT EXISTS highlights TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE projects ADD COLUMN IF NOT EXISTS image      TEXT NOT NULL DEFAULT ''`,
	`ALTER TABLE projects ADD COLUMN IF NOT EXISTS note       TEXT NOT NULL DEFAULT ''`,
	`CREATE INDEX IF NOT EXISTS projects_category_idx ON projects(category)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS projects_slug_idx ON projects(category, slug) WHERE slug <> ''`,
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

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second) // Neon may need to wake up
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

// seedProjects adds starting projects (sampleProjects in data.go) that are not in the database yet.
// It is safe to run again: a project that already exists (same category and slug) is skipped.
func seedProjects(ctx context.Context) {
	added := 0
	for _, p := range sampleProjects {
		res, err := db.ExecContext(ctx,
			`INSERT INTO projects (slug, title, summary, category, tags, url, featured, audience, highlights, image, note, created_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
			 ON CONFLICT (category, slug) WHERE slug <> '' DO NOTHING`,
			p.Slug, p.Title, p.Summary, p.Category, strings.Join(p.Tags, ","), p.URL, p.Featured,
			p.Audience, strings.Join(p.Highlights, "\n"), p.Image, p.Note, p.CreatedAt)
		if err != nil {
			log.Println("seed:", err)
			continue
		}
		if n, _ := res.RowsAffected(); n > 0 {
			added++
		}
	}
	log.Printf("seed: added %d project(s)", added)
}

func dbProjects() ([]Project, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := db.QueryContext(ctx,
		`SELECT id, slug, title, summary, category, tags, url, featured, audience, highlights, image, note, created_at
		 FROM projects ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Project
	for rows.Next() {
		var p Project
		var tags, highlights string
		if err := rows.Scan(&p.ID, &p.Slug, &p.Title, &p.Summary, &p.Category, &tags, &p.URL, &p.Featured,
			&p.Audience, &highlights, &p.Image, &p.Note, &p.CreatedAt); err != nil {
			return nil, err
		}
		for _, t := range strings.Split(tags, ",") {
			if t = strings.TrimSpace(t); t != "" {
				p.Tags = append(p.Tags, t)
			}
		}
		for _, h := range strings.Split(highlights, "\n") {
			if h = strings.TrimSpace(h); h != "" {
				p.Highlights = append(p.Highlights, h)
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
