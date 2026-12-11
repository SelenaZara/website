package main

import (
	"fmt"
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
}

// Project is one card/row on the site. In production these come from the database.
type Project struct {
	ID        int
	Title     string
	Summary   string
	Category  string // matches Category.Slug
	Tags      []string
	URL       string
	Featured  bool
	CreatedAt time.Time
}

// MoneyGuide is one earning-app guide (home page card + Money page card).
type MoneyGuide struct {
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

var categories = []Category{
	{"games", "Games", "Game", "Playable right in your browser.",
		"Small games I built that you can play right in your browser.", "projects"},
	{"research-tools", "Research Tools", "Research Tool", "Tools built to help researchers.",
		"Tools I built to help researchers, like exam timetabling.", "projects"},
	{"knowledge", "Knowledge", "Article", "Notes, articles and things I have learned.",
		"Notes, articles and things I have learned along the way.", "articles"},
	{"practice", "Practice", "Practice", "Experiments, like factory and database tests.",
		"Experiments and small projects to try out ideas, like factory topics and database tests.", "projects"},
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// Sample data so the site runs before the database has real projects.
var sampleProjects = []Project{
	{1, "Sample Game", "A placeholder game. Replace me with a real one.", "games", []string{"Browser"}, "https://github.com/SelenaZara/my-public-website", true, day(2026, 11, 20)},
	{2, "Exam Timetabling", "A scheduling tool for exam timetables.", "research-tools", []string{"Scheduling"}, "https://github.com/SelenaZara/my-public-website", true, day(2026, 11, 18)},
	{3, "Research Notes", "A placeholder knowledge entry.", "knowledge", []string{"Notes"}, "https://github.com/SelenaZara/my-public-website", false, day(2026, 11, 10)},
	{4, "Factory Simulation", "A small experiment, such as a factory simulation.", "practice", []string{"Factory"}, "https://github.com/SelenaZara/my-public-website", true, day(2026, 11, 25)},
	{5, "Test Database", "A practice project for trying out databases.", "practice", []string{"Database"}, "https://github.com/SelenaZara/my-public-website", false, day(2026, 11, 22)},
	{6, "Sorting Playground", "Trying out classic algorithms.", "practice", []string{"Algorithms"}, "https://github.com/SelenaZara/my-public-website", false, day(2026, 11, 15)},
	{7, "Mini Web Page", "A small web experiment.", "practice", []string{"Web"}, "https://github.com/SelenaZara/my-public-website", false, day(2026, 11, 5)},
}

var moneyGuides = []MoneyGuide{
	{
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
		Name:       "Higgsfield",
		Tag:        "AI video",
		Card:       "Create AI videos for your social media.",
		CardReward: "Make AI videos for your own content.",
		Steps:      []string{"Open my Higgsfield link.", "Create your account.", "Choose a style or write your idea.", "Generate AI videos for your own content."},
		Note:       "This link gives no bonus or discount. It just supports me.",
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
