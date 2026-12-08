package main

import (
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

const pageSize = 10

type Base struct {
	SiteName  string
	CoffeeURL string
	Title     string
	Nav       []Category
	Active    string
	Stats     Stats
}

func newBase(title, active string) Base {
	return Base{SiteName: siteName, CoffeeURL: coffeeURL, Title: title, Nav: categories, Active: active, Stats: currentStats()}
}

func render(w http.ResponseWriter, name string, data any) {
	if err := pages[name].ExecuteTemplate(w, "base", data); err != nil {
		log.Println("template error:", err)
		http.Error(w, "something went wrong", http.StatusInternalServerError)
	}
}

type tile struct {
	Category
	Count int
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	counts := map[string]int{}
	var featured []Project
	for _, p := range allProjects() {
		counts[p.Category]++
		if p.Featured {
			featured = append(featured, p)
		}
	}
	var tiles []tile
	for _, c := range categories {
		tiles = append(tiles, tile{c, counts[c.Slug]})
	}
	render(w, "home", struct {
		Base
		Tiles    []tile
		Featured []Project
	}{newBase("Home", "home"), tiles, featured})
}

func categoryHandler(w http.ResponseWriter, r *http.Request) {
	cat, ok := findCategory(r.PathValue("slug"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tag := r.URL.Query().Get("tag")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	tagSet := map[string]bool{}
	var matched []Project
	for _, p := range allProjects() {
		if p.Category != cat.Slug {
			continue
		}
		for _, t := range p.Tags {
			tagSet[t] = true
		}
		if tag != "" && !hasTag(p, tag) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(p.Title+" "+p.Summary), strings.ToLower(q)) {
			continue
		}
		matched = append(matched, p)
	}
	var tags []string
	for t := range tagSet {
		tags = append(tags, t)
	}
	sort.Strings(tags)

	totalPages := (len(matched) + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}
	start := (page - 1) * pageSize
	end := start + pageSize
	if end > len(matched) {
		end = len(matched)
	}

	link := func(p int, t string) string {
		v := url.Values{}
		if q != "" {
			v.Set("q", q)
		}
		if t != "" {
			v.Set("tag", t)
		}
		if p > 1 {
			v.Set("page", strconv.Itoa(p))
		}
		s := "/category/" + cat.Slug
		if len(v) > 0 {
			s += "?" + v.Encode()
		}
		return s
	}
	type tagLink struct {
		Name, URL string
		On        bool
	}
	var tagLinks []tagLink
	for _, t := range tags {
		target := t
		if t == tag {
			target = "" // click again to clear
		}
		tagLinks = append(tagLinks, tagLink{t, link(1, target), t == tag})
	}

	data := struct {
		Base
		Cat        Category
		Projects   []Project
		Query, Tag string
		Total      int
		Tags       []tagLink
		Page       int
		TotalPages int
		PrevURL    string
		NextURL    string
	}{
		Base: newBase(cat.Name, cat.Slug), Cat: cat, Projects: matched[start:end],
		Query: q, Tag: tag, Total: len(matched), Tags: tagLinks,
		Page: page, TotalPages: totalPages,
	}
	if page > 1 {
		data.PrevURL = link(page-1, tag)
	}
	if page < totalPages {
		data.NextURL = link(page+1, tag)
	}
	render(w, "category", data)
}

func hasTag(p Project, tag string) bool {
	for _, t := range p.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

func moneyHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "money", struct {
		Base
		Guides []MoneyGuide
	}{newBase("Money", "money"), moneyGuides})
}
