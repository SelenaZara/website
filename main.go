package main

/*Author: Farah Nadia binti Mohd Shokkan                                                                                                                               */
import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

const (
	siteName     = "Selena Zara"
	coffeeURL    = "https://buymeacoffee.com/selenazara"
	githubURL    = "https://github.com/SelenaZara"
	contactEmail = "selenazara200@gmail.com"
)

var pages = map[string]*template.Template{}

func loadTemplates() {
	for _, name := range []string{"home", "category", "money", "about", "project"} {
		pages[name] = template.Must(template.ParseFS(templateFS, "templates/base.html", "templates/"+name+".html"))
	}
}

// attachLogos looks for static/logos/<slug>.(svg|png|webp|jpg) and uses it on the Money guides when found.
func attachLogos() {
	for i := range moneyGuides {
		for _, ext := range []string{".svg", ".png", ".webp", ".jpg"} {
			p := "static/logos/" + moneyGuides[i].Slug + ext
			if _, err := fs.Stat(staticFS, p); err == nil {
				moneyGuides[i].Logo = "/" + p
				break
			}
		}
	}
}

func main() {
	loadTemplates()
	attachLogos()
	initDB()

	mux := http.NewServeMux()
	sub, _ := fs.Sub(staticFS, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))

	mux.HandleFunc("GET /{$}", homeHandler)
	mux.HandleFunc("GET /money", moneyHandler)
	mux.HandleFunc("GET /about", aboutHandler)
	mux.HandleFunc("GET /search", searchHandler)
	mux.HandleFunc("GET /category/{slug}", categoryHandler)
	mux.HandleFunc("GET /category/{slug}/{project}", projectHandler)
	mux.HandleFunc("GET /robots.txt", robotsHandler)
	mux.HandleFunc("GET /sitemap.xml", sitemapHandler)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })

	port := os.Getenv("PORT") // Render sets this
	if port == "" {
		port = "8080"
	}
	log.Println("listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, countVisits(mux)))
}
