package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"strings"
	"time"
)

// Stats are the numbers shown in the footer.
type Stats struct {
	Online  int64 // active in the last 5 minutes
	Today   int64 // visits today (Malaysia time)
	Total   int64 // visits all time
	Enabled bool  // false when there is no database
}

const myToday = `(now() AT TIME ZONE 'Asia/Kuala_Lumpur')::date`

func currentStats() Stats {
	var s Stats
	if db == nil {
		return s
	}
	s.Enabled = true
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM visitors_online WHERE last_seen > now() - interval '5 minutes'`).Scan(&s.Online)
	db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(count) FILTER (WHERE day = `+myToday+`), 0), COALESCE(SUM(count), 0) FROM visits_daily`).
		Scan(&s.Today, &s.Total)
	return s
}

func randomID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// countVisits sets a visitor cookie and records page views (not static files).
// A "visit" = a visitor with no activity for 30+ minutes comes back.
func countVisits(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if db != nil && r.Method == http.MethodGet && countable(r) {
			id := ""
			if c, err := r.Cookie("vid"); err == nil && len(c.Value) == 32 {
				id = c.Value
			} else {
				id = randomID()
				http.SetCookie(w, &http.Cookie{Name: "vid", Value: id, Path: "/",
					MaxAge: 60 * 60 * 24 * 365, HttpOnly: true, SameSite: http.SameSiteLaxMode})
			}
			go touchVisitor(id)
		}
		next.ServeHTTP(w, r)
	})
}

// countable is false for files, health checks, the sitemap/robots files and bots, so they do not inflate the numbers.
func countable(r *http.Request) bool {
	p := r.URL.Path
	if strings.HasPrefix(p, "/static/") || p == "/healthz" || p == "/robots.txt" || p == "/sitemap.xml" {
		return false
	}
	ua := strings.ToLower(r.UserAgent())
	if ua == "" {
		return false
	}
	for _, w := range []string{"bot", "crawl", "spider", "slurp", "preview", "curl", "wget", "monitor", "uptime"} {
		if strings.Contains(ua, w) {
			return false
		}
	}
	return true
}

func touchVisitor(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var newVisit bool
	err := db.QueryRowContext(ctx,
		`SELECT NOT EXISTS (SELECT 1 FROM visitors_online WHERE visitor_id = $1 AND last_seen > now() - interval '30 minutes')`,
		id).Scan(&newVisit)
	if err != nil {
		log.Println("counter:", err)
		return
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO visitors_online (visitor_id, last_seen) VALUES ($1, now())
		 ON CONFLICT (visitor_id) DO UPDATE SET last_seen = now()`, id); err != nil {
		log.Println("counter:", err)
		return
	}
	if newVisit {
		db.ExecContext(ctx,
			`INSERT INTO visits_daily (day, count) VALUES (`+myToday+`, 1)
			 ON CONFLICT (day) DO UPDATE SET count = visits_daily.count + 1`)
		db.ExecContext(ctx, `DELETE FROM visitors_online WHERE last_seen < now() - interval '1 day'`)
	}
}
