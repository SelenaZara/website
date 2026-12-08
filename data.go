package main

// Category is one of the four project sections (Money is a separate page).
type Category struct {
	Slug  string
	Name  string
	Emoji string
	Blurb string
}

// Project is one card/row on the site. In step 2 these move into the database.
type Project struct {
	ID       int
	Title    string
	Summary  string
	Category string // matches Category.Slug
	Tags     []string
	URL      string
	Featured bool
}

// MoneyGuide is one earning-app guide on the Money page.
type MoneyGuide struct {
	Name   string
	Reward string
	Intro  string
	Steps  []string
	Code   string
	Link   string
}

var categories = []Category{
	{"games", "Games", "🎮", "Little games I built and you can play."},
	{"research-tools", "Research Tools", "🔬", "Tools made for researchers, like timetabling."},
	{"knowledge", "Knowledge", "📚", "Notes and research I want to share."},
	{"practice", "Practice", "🧪", "Random practice projects and experiments."},
}

// Sample data so the site runs before the database exists.
// Replace with your real projects (or load them from the DB in step 2).
var sampleProjects = []Project{
	{1, "Sample Game", "A placeholder game card. Replace me with a real game.", "games", []string{"go", "browser"}, "https://github.com/SelenaZara", true},
	{2, "Exam Timetabling", "A scheduling tool for exam timetables.", "research-tools", []string{"scheduling", "optimization"}, "https://github.com/SelenaZara", true},
	{3, "Research Notes", "A placeholder knowledge entry.", "knowledge", []string{"notes"}, "https://github.com/SelenaZara", false},
	{4, "Test Database", "A practice project for trying out databases.", "practice", []string{"sql", "postgresql"}, "https://github.com/SelenaZara", true},
	{5, "Factory Practice", "A placeholder practice project.", "practice", []string{"factory"}, "https://github.com/SelenaZara", false},
}

// Fill in your real referral codes and links before going live.
var moneyGuides = []MoneyGuide{
	{
		Name:   "Macadam",
		Reward: "RM35 after you finish the task",
		Intro:  "Sign up with my referral code and complete the starter task to get the reward.",
		Steps:  []string{"Download the app", "Sign up using my referral code", "Complete the task", "Receive your reward"},
		Code:   "Y55M8N",
		Link:   "https://macadam.app/i/y55m8n?v=1",
	},
	{
		Name:   "ShopBack",
		Reward: "Reward after you finish the tasks",
		Intro:  "Use my referral code when you sign up, then complete the required tasks.",
		Steps:  []string{"Download the app", "Sign up using my referral code", "Complete the tasks", "Receive your reward"},
		Code:   "e5cscM",
		Link:   "https://app.shopback.com/mKGQx03Yl8b",
	},
	{
		Name:   "Higgsfield AI",
		Reward: "Generate AI videos for your own use",
		Intro:  "This link gives no bonus or discount; it only supports me. The benefit for you is being able to generate AI videos for yourself.",
		Steps:  []string{"Open my link", "Create an account", "Pick a video tool", "Generate your video"},
		Code:   "",
		Link:   "https://higgsfield.ai?fpr=nadia-a27297",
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
