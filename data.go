package main

import (
	"fmt"
	"html/template"
	"net/url"
	"strings"
	"time"
)

// Category is one of the four project sections (Money is its own page).
type Category struct {
	Slug  string
	Name  string
	Label string // singular label shown on cards, e.g. "Game"
	Blurb string // short line on the homepage tile
	Intro string // longer line in the category page header
	Unit  string // "projects", "articles"

	CalloutTitle string // optional highlighted box at the top of the category page
	Callout      string // its text; separate paragraphs with a blank line
}

// Project is one card/row on the site. In production these come from the database.
type Project struct {
	ID         int
	Slug       string // makes the project's own page: /category/games/floating-wonders (empty = link-only entry)
	Title      string
	Summary    string
	Category   string // matches Category.Slug
	Tags       []string
	URL        string // where the game or app lives (opens in a new tab)
	Featured   bool
	Audience   string   // e.g. "Ages 1–3" or "Researchers / Higher Ed"
	Highlights []string // bullet points on the project page
	Image      string   // illustration, e.g. /static/projects/floating-wonders.svg
	Note       string   // optional highlighted text on the project page; paragraphs separated by a blank line
	CreatedAt  time.Time
}

// Path is the project's own page on this site ("" when it has no slug).
func (p Project) Path() string {
	if p.Slug == "" {
		return ""
	}
	return "/category/" + p.Category + "/" + p.Slug
}

// Href is where a card links to: the project's own page, or its external URL when it has no page.
func (p Project) Href() string {
	if path := p.Path(); path != "" {
		return path
	}
	if p.URL == "" {
		return "#"
	}
	return p.URL
}

// External is true when Href leaves this site (so the link opens in a new tab).
func (p Project) External() bool { return p.Path() == "" && p.URL != "" }

// MoneyGuide is one earning-app guide (home page card + Money page card).
type MoneyGuide struct {
	Slug       string // used to find the logo: static/logos/<slug>.png (or .svg, .webp, .jpg)
	Logo       string // filled in at startup when a logo file exists
	Name       string
	Tag        string // small pill top-right on the Money page, e.g. "AI video"
	Badge      string // pill under the name on the Money page
	Card       string // description on the home page card
	CardReward string // bold reward line on the home page card
	Steps      []string
	Code       string // empty = no code box
	Note       string // small muted note (optional)
	Link       string
	Button     string
}

// Initial is the letter shown in the badge until a logo file is added.
func (g MoneyGuide) Initial() string {
	for _, r := range g.Name {
		return strings.ToUpper(string(r))
	}
	return ""
}

const umpNote = "This system was developed during my postgraduate studies at Universiti Malaysia Pahang (UMP). " +
	"Due to personal circumstances, I was unable to complete my postgraduate programme — but rather than leaving this work behind, " +
	"I have chosen to release it publicly so it can benefit researchers, students, and developers around the world.\n\n" +
	"I hope this project serves as a useful reference or foundation for anyone working on examination timetabling, " +
	"combinatorial optimization, or related academic scheduling problems."

var categories = []Category{
	{
		Slug: "games", Name: "Games", Label: "Game",
		Blurb: "Playable right in your browser.",
		Intro: "Small games I built that you can play right in your browser.",
		Unit:  "projects",
	},
	{
		Slug: "research-tools", Name: "Research Tools", Label: "Research Tool",
		Blurb:        "Tools built to help researchers.",
		Intro:        "Tools I built to help researchers, like exam timetabling.",
		Unit:         "projects",
		CalloutTitle: "Why the UMP timetabling project is public",
		Callout:      umpNote,
	},
	{
		Slug: "knowledge", Name: "Knowledge", Label: "Article",
		Blurb: "Notes, articles and things I have learned.",
		Intro: "Notes, articles and things I have learned along the way.",
		Unit:  "articles",
	},
	{
		Slug: "practice", Name: "Practice", Label: "Practice",
		Blurb: "Experiments, like factory and database tests.",
		Intro: "Experiments and small projects to try out ideas, like factory topics and database tests.",
		Unit:  "projects",
	},
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// They are used when there is no database, and SEED=1 adds any that are missing to the database.
var sampleProjects = []Project{
	{
		ID: 1, Slug: "floating-wonders", Title: "Floating Wonders",
		Summary:  "Antigravity popping game with oversized hitboxes, gentle chimes and zero frustration.",
		Category: "games", Tags: []string{"kids", "antigravity", "sensory"},
		URL: "https://game-kids-1-3.onrender.com/", Featured: true, Audience: "Ages 1–3",
		Image:     "/static/projects/floating-wonders.svg",
		CreatedAt: day(2026, 11, 3),
		Highlights: []string{
			"Antigravity motion: floating bubbles, stars and planets rise gently with a soft sway.",
			"Oversized hitboxes: a generous touch buffer so little fingers always succeed.",
			"Multi-touch friendly: toddlers can tap freely with several fingers or a palm without lag.",
			"Soothing pentatonic chimes: gentle sounds that never clash or feel harsh.",
			"No lose conditions: no menus, timers or penalties, just instant positive feedback.",
		},
	},
	{
		ID: 2, Slug: "space-antigravity", Title: "Space Antigravity",
		Summary:  "Space-themed antigravity sorting and matching game that builds motor skills and logic.",
		Category: "games", Tags: []string{"kids", "space", "matching"},
		URL: "https://game-kids-4-6.onrender.com/", Featured: true, Audience: "Ages 4–6",
		Image:     "/static/projects/space-antigravity.svg",
		CreatedAt: day(2026, 11, 2),
		Highlights: []string{
			"Cosmic physics: space items drift and float through zero gravity.",
			"Interactive pod matching: drag-and-drop or touch sorting that exercises thinking skills.",
			"Rewarding milestones: particle effects, audio celebrations and visual feedback for every match.",
			"Tablet and touch optimised: smooth on iPads, Android tablets and phones.",
			"Fast and lightweight: a small Go server hosted on Render.",
		},
	},
	{
		ID: 3, Slug: "year-1-language-quest", Title: "Year 1 Language Quest",
		Summary:  "Interactive literacy and spelling mini-games aligned with standard primary curriculum skills.",
		Category: "games", Tags: []string{"kids", "literacy", "spelling"},
		URL: "https://game-my-year1-english.onrender.com/", Audience: "Ages 6–7 (Year 1)",
		Image:     "/static/projects/year-1-language-quest.svg",
		CreatedAt: day(2026, 11, 1),
		Highlights: []string{
			"Curriculum-aligned literacy: vowels, consonants, syllable building (KV/KVK) and word matching.",
			"Voice and audio guidance: spoken pronunciations and positive voice encouragement.",
			"Engaging mini-games: letter discovery, drag-and-drop syllable connections and word unscrambling.",
			"Gamified rewards: star badges, confetti and score tracking.",
			"Go-powered web app: Go templates with lightweight JavaScript for fast loading.",
		},
	},
	{
		ID: 4, Slug: "ump-exam-timetabling", Title: "UMP Examination Timetabling (ETP) Solver",
		Summary:  "Multi-campus examination timetabling solver using graph heuristics and local search metaheuristics.",
		Category: "research-tools", Tags: []string{"timetabling", "optimisation", "metaheuristics"},
		URL: "https://etp-ump.onrender.com/", Featured: true, Audience: "Researchers / Higher Ed",
		Image:     "/static/projects/ump-exam-timetabling.svg",
		Note:      umpNote,
		CreatedAt: day(2026, 10, 20),
		Highlights: []string{
			"Multi-campus allocation: schedules exams across the Gambang and Pekan campuses over 30 examination periods without student overlap conflicts.",
			"Initial phase: constructive graph heuristics (Largest Degree, Largest Enrolment, Saturation Degree) build feasible starting schedules.",
			"Improvement phase: local search metaheuristics (Hill Climbing, Late Acceptance Hill Climbing, Step-Counting Hill Climbing).",
			"Conflict and distance matrices: computes student co-occurrences and room or campus distance penalties.",
			"Java backend: Java algorithms designed for research evaluation and desktop-like web interaction.",
		},
	},
}

var moneyGuides = []MoneyGuide{
	{
		Slug:       "macadam",
		Name:       "Macadam",
		Badge:      "RM35 after the task",
		Card:       "Download the app, use my code and finish the task.",
		CardReward: "Get RM35 after completing the task.",
		Steps:      []string{"Download the Macadam app.", "Sign up and enter my referral code.", "Complete the task inside the app.", "Receive your RM35 reward."},
		Code:       "Y55M8N",
		Link:       "https://macadam.app/i/y55m8n?v=1",
		Button:     "Download Macadam",
	},
	{
		Slug:       "shopback",
		Name:       "ShopBack",
		Badge:      "Reward after tasks",
		Card:       "Download the app, use my code and finish the tasks.",
		CardReward: "Earn rewards after completing tasks.",
		Steps:      []string{"Download the ShopBack app.", "Sign up and enter my referral code.", "Complete the tasks inside the app.", "Receive your reward."},
		Code:       "e5cscM",
		Link:       "https://app.shopback.com/mKGQx03Yl8b",
		Button:     "Download ShopBack",
	},
	{
		Slug:       "higgsfield",
		Name:       "Higgsfield",
		Tag:        "AI video",
		Card:       "Create AI videos for your social media.",
		CardReward: "Make AI videos for your own content.",
		Steps:      []string{"Open my Higgsfield link.", "Create your account.", "Choose a style or write your idea.", "Generate AI videos for your own content."},
		Link:       "https://higgsfield.ai?fpr=nadia-a27297",
		Button:     "Try Higgsfield",
	},
}

func findCategory(slug string) (Category, bool) {
	for _, c := range categories {
		if c.Slug == slug {
			return c, true
		}
	}
	return Category{}, false
}

func plural(n int, unit string) string {
	if n == 1 {
		unit = strings.TrimSuffix(unit, "s")
	}
	return fmt.Sprintf("%d %s", n, unit)
}

// paragraphs splits text on blank lines.
func paragraphs(s string) []string {
	var out []string
	for _, p := range strings.Split(s, "\n\n") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ideaMailto builds the "email me your game idea" link with a ready-made subject and questions.
func ideaMailto() template.URL {
	enc := func(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
	return template.URL("mailto:" + contactEmail +
		"?subject=" + enc("Game idea for Selena Zara") +
		"&body=" + enc("Hi Selena,\n\nMy game idea:\n\nAge group:\n\nWhat should happen in the game:\n"))
}
