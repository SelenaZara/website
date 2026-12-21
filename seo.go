package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
)

// siteBase is the public address of the site. Set SITE_URL on Render
// (for example https://selenazara.onrender.com) so sitemap links are always right.
func siteBase(r *http.Request) string {
	if s := strings.TrimRight(os.Getenv("SITE_URL"), "/"); s != "" {
		return s
	}
	scheme := r.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		scheme = "http"
	}
	return scheme + "://" + r.Host
}

func robotsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "User-agent: *\nAllow: /\nDisallow: /search\n\nSitemap: %s/sitemap.xml\n", siteBase(r))
}

func sitemapHandler(w http.ResponseWriter, r *http.Request) {
	base := siteBase(r)
	paths := []string{"/", "/money", "/about"}
	for _, c := range categories {
		paths = append(paths, "/category/"+c.Slug)
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	fmt.Fprint(w, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	for _, p := range paths {
		fmt.Fprintf(w, "  <url><loc>%s%s</loc></url>\n", base, p)
	}
	fmt.Fprint(w, "</urlset>\n")
}
