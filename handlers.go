package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const pageSize = 8

// Base holds what every page needs (header, footer, visitor card).
type Base struct {
	SiteName     string
	CoffeeURL    string
	GithubURL    string
	Email        string
	Year         int
	Title        string
	Description  string
	Nav          []Category
	Active       string
	Stats        Stats
	GoogleVerify string
	Noindex      bool // true for search results, so Google does not list them
}

func newBase(title, desc, active string) Base {
	return Base{
		SiteName: siteName, CoffeeURL: coffeeURL, GithubURL: githubURL, Email: contactEmail,
		Year: time.Now().Year(), Title: title, Description: desc,
		Nav: categories, Active: active, Stats: currentStats(),
		GoogleVerify: os.Getenv("GOOGLE_SITE_VERIFICATION"),
	}
}

func render(w http.ResponseWriter, name string, data any) {
	if err := pages[name].ExecuteTemplate(w, "base", data); err != nil {
		log.Println("template error:", err)
		http.Error(w, "something went wrong", http.StatusInternalServerError)
	}
}

// ---------- home ----------

type Tile struct {
	Slug, Name, Blurb, URL, Text string
}

// Card is a project plus its category label, for the Featured section.
type Card struct {
	Project
	Label   string
	CatSlug string
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	counts := map[string]int{}
	var featured []Card
	for _, p := range allProjects() {
		counts[p.Category]++
		if p.Featured && len(featured) < 3 {
			label, slug := p.Category, p.Category
			if c, ok := findCategory(p.Category); ok {
				label, slug = c.Label, c.Slug
			}
			featured = append(featured, Card{p, label, slug})
		}
	}
	var tiles []Tile
	for _, c := range categories {
		tiles = append(tiles, Tile{c.Slug, c.Name, c.Blurb, "/category/" + c.Slug, plural(counts[c.Slug], c.Unit)})
	}
	tiles = append(tiles, Tile{"money", "Money", "Guides to earn rewards with apps.", "/money", plural(len(moneyGuides), "guides")})

	render(w, "home", struct {
		Base
		Tiles    []Tile
		Guides   []MoneyGuide
		Featured []Card
	}{
		newBase("Selena Zara | Games, research tools and ways to earn",
			"Games, research tools, knowledge, experiments and ways to earn, all in one place.", "home"),
		tiles, moneyGuides, featured,
	})
}

// ---------- category + search ----------

type PageLink struct {
	Label    string
	URL      string
	Current  bool
	Gap      bool
	Disabled bool
}

type Row struct {
	Project
	Pill string
}

type ListPage struct {
	Base
	Heading, Intro, Crumb, BasePath, Placeholder, Unit string
	Query, Tag, Sort                                   string
	Total, From, To                                    int
	Tags                                               []PageLink
	Rows                                               []Row
	Pages                                              []PageLink

	CalloutTitle string       // highlighted box (Research Tools: the UMP background text)
	Callout      []string     // its paragraphs
	IdeaMailto   template.URL // "email me your game idea" link, set on the Games page
}

func categoryHandler(w http.ResponseWriter, r *http.Request) {
	cat, ok := findCategory(r.PathValue("slug"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	listing(w, r, &cat)
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	listing(w, r, nil)
}

func listing(w http.ResponseWriter, r *http.Request, cat *Category) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tag := r.URL.Query().Get("tag")
	srt := r.URL.Query().Get("sort")
	if srt != "oldest" && srt != "az" {
		srt = "newest"
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	basePath, heading, intro, crumb := "/search", "Search results", "Search every project on the site.", "Search"
	placeholder, unit, active := "Search all projects", "projects", ""
	if cat != nil {
		basePath, heading, intro, crumb = "/category/"+cat.Slug, cat.Name, cat.Intro, cat.Name
		placeholder, unit, active = "Search "+cat.Name+" projects", cat.Unit, cat.Slug
	} else if q != "" {
		intro = "Results for “" + q + "”."
	}

	tagSet := map[string]bool{}
	var matched []Project
	for _, p := range allProjects() {
		if cat != nil && p.Category != cat.Slug {
			continue
		}
		for _, t := range p.Tags {
			tagSet[t] = true
		}
		if tag != "" && !hasTag(p, tag) {
			continue
		}
		hay := strings.ToLower(p.Title + " " + p.Summary + " " + p.Audience + " " + strings.Join(p.Tags, " "))
		if q != "" && !strings.Contains(hay, strings.ToLower(q)) {
			continue
		}
		matched = append(matched, p)
	}
	sort.SliceStable(matched, func(i, j int) bool {
		switch srt {
		case "oldest":
			return matched[i].CreatedAt.Before(matched[j].CreatedAt)
		case "az":
			return strings.ToLower(matched[i].Title) < strings.ToLower(matched[j].Title)
		}
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})

	link := func(p int, t string) string {
		v := url.Values{}
		if q != "" {
			v.Set("q", q)
		}
		if t != "" {
			v.Set("tag", t)
		}
		if srt != "newest" {
			v.Set("sort", srt)
		}
		if p > 1 {
			v.Set("page", strconv.Itoa(p))
		}
		if len(v) == 0 {
			return basePath
		}
		return basePath + "?" + v.Encode()
	}

	var tagNames []string
	for t := range tagSet {
		tagNames = append(tagNames, t)
	}
	sort.Strings(tagNames)
	var tagLinks []PageLink
	if len(tagNames) > 0 {
		tagLinks = append(tagLinks, PageLink{Label: "All", URL: link(1, ""), Current: tag == ""})
		for _, t := range tagNames {
			tagLinks = append(tagLinks, PageLink{Label: t, URL: link(1, t), Current: t == tag})
		}
	}

	total := len(matched)
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}
	start := (page - 1) * pageSize
	end := start + pageSize
	if end > total {
		end = total
	}
	from := 0
	if total > 0 {
		from = start + 1
	}

	rows := []Row{}
	for _, p := range matched[start:end] {
		pill := p.Category
		if c, ok := findCategory(p.Category); ok {
			pill = c.Label
		}
		if p.Audience != "" {
			pill = p.Audience
		} else if len(p.Tags) > 0 {
			pill = p.Tags[0]
		}
		rows = append(rows, Row{p, pill})
	}

	var pages []PageLink
	if totalPages > 1 {
		prev := PageLink{Label: "Previous", Disabled: page == 1}
		if page > 1 {
			prev.URL = link(page-1, tag)
		}
		pages = append(pages, prev)
		last := 0
		for n := 1; n <= totalPages; n++ {
			near := n-page >= -1 && n-page <= 1
			if n == 1 || n == totalPages || near || (page <= 2 && n <= 3) {
				if last != 0 && n-last > 1 {
					pages = append(pages, PageLink{Label: "…", Gap: true})
				}
				pages = append(pages, PageLink{Label: strconv.Itoa(n), URL: link(n, tag), Current: n == page})
				last = n
			}
		}
		next := PageLink{Label: "Next", Disabled: page == totalPages}
		if page < totalPages {
			next.URL = link(page+1, tag)
		}
		pages = append(pages, next)
	}

	base := newBase(heading+" | "+siteName, intro, active)
	base.Noindex = cat == nil || q != "" || tag != ""

	lp := ListPage{
		Base:    base,
		Heading: heading, Intro: intro, Crumb: crumb, BasePath: basePath,
		Placeholder: placeholder, Unit: unit,
		Query: q, Tag: tag, Sort: srt,
		Total: total, From: from, To: end,
		Tags: tagLinks, Rows: rows, Pages: pages,
	}
	if cat != nil {
		lp.CalloutTitle = cat.CalloutTitle
		lp.Callout = paragraphs(cat.Callout)
		if cat.Slug == "games" {
			lp.IdeaMailto = ideaMailto()
		}
	}
	render(w, "category", lp)
}

func hasTag(p Project, tag string) bool {
	for _, t := range p.Tags {
		if strings.EqualFold(t, tag) {
			return true
		}
	}
	return false
}

// ---------- a single project's page ----------

type ProjectPage struct {
	Base
	Project    Project
	Category   Category
	Notes      []string
	CTA        string       // button text: "Play now" or "Launch app"
	IdeaMailto template.URL // set for games
	JSONLD     template.JS  // structured data for Google
}

func projectHandler(w http.ResponseWriter, r *http.Request) {
	cat, ok := findCategory(r.PathValue("slug"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	slug := r.PathValue("project")
	var found *Project
	for _, p := range allProjects() {
		if p.Category == cat.Slug && p.Slug != "" && p.Slug == slug {
			pp := p
			found = &pp
			break
		}
	}
	if found == nil {
		http.NotFound(w, r)
		return
	}

	cta := "Launch app"
	var idea template.URL
	if cat.Slug == "games" {
		cta = "Play now"
		idea = ideaMailto()
	}
	render(w, "project", ProjectPage{
		Base:       newBase(found.Title+" | "+siteName, found.Summary, cat.Slug),
		Project:    *found,
		Category:   cat,
		Notes:      paragraphs(found.Note),
		CTA:        cta,
		IdeaMailto: idea,
		JSONLD:     projectJSONLD(siteBase(r), cat, *found),
	})
}

// projectJSONLD describes the project to Google as structured data.
func projectJSONLD(base string, cat Category, p Project) template.JS {
	appCategory := "UtilitiesApplication"
	switch cat.Slug {
	case "games":
		appCategory = "GameApplication"
	case "research-tools":
		appCategory = "EducationalApplication"
	}
	m := map[string]any{
		"@context":            "https://schema.org",
		"@type":               "SoftwareApplication",
		"name":                p.Title,
		"description":         p.Summary,
		"url":                 base + p.Path(),
		"applicationCategory": appCategory,
		"operatingSystem":     "Web browser",
		"offers":              map[string]any{"@type": "Offer", "price": "0", "priceCurrency": "MYR"},
		"author":              map[string]any{"@type": "Person", "name": siteName},
	}
	b, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return template.JS(string(b))
}

// ---------- money + about ----------

func moneyHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "money", struct {
		Base
		Guides []MoneyGuide
	}{
		newBase("Money | "+siteName, "Guides to earn rewards with apps like Macadam, ShopBack and Higgsfield.", "money"),
		moneyGuides,
	})
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "about", struct{ Base }{
		newBase("About | "+siteName, "About Selena Zara and this website.", "about"),
	})
}
