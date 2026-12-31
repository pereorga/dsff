// Package main implements a web server for the Diccionari de Sinònims de Frases Fetes.
//
// The server is responsible for the following:
//   - Loading dictionary data from a gzipped JSON file.
//   - Parsing HTML templates for rendering web pages.
//   - Handling HTTP requests for search, letter, and concept pages.
//   - Serving static assets such as CSS, JavaScript, and images.
//   - Redirecting legacy URLs to their new counterparts.
package main

import (
	"embed"
	"html/template"
	"log"
	"net/http"
	"time"
)

const (
	BaseCanonicalURL     = "https://dsff.uab.cat"
	DefaultPageSize      = 10
	SearchModeConte      = "Conté"
	SearchModeComencaPer = "Comença per"
	SearchModeAcabaEn    = "Acaba en"
	SearchModeCoincident = "Coincident"
)

var (
	stylesheet   asset
	searchScript asset
)

var (
	NotFoundTemplate *template.Template
	MainTemplate     *template.Template
)

//go:embed templates/*.html templates/pages/*.html
var TemplateFS embed.FS

var (
	// AllEntries contains all dictionary entries loaded from the data file.
	AllEntries []Entry
	// PhrasesMap maps phrases to their existence for quick lookup.
	PhrasesMap map[string]bool
	// ConceptsByFirstLetter maps initial letters to their associated concepts.
	ConceptsByFirstLetter map[string][]string
	// ConceptLetters contains the sorted unique initial letters of all concepts.
	ConceptLetters []string
	// EntriesByConceptSlug maps lowercase concept slugs to their pre-sorted entries.
	EntriesByConceptSlug map[string][]Entry
)

func initTemplates() {
	// Parse the HTML templates from the embedded filesystem.
	// main.html is the layout; templates/pages/*.html define static page partials.
	MainTemplate = template.Must(template.New("main.html").ParseFS(
		TemplateFS,
		"templates/main.html",
		"templates/pages/*.html",
	))
	NotFoundTemplate = template.Must(template.New("404.html").ParseFS(TemplateFS, "templates/404.html"))
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()

	// Exact homepage only; plain "GET /" would catch every unmatched path.
	mux.HandleFunc("GET /{$}", searchHandler)
	mux.HandleFunc("GET /lletra/{letter}", letterHandler)
	mux.HandleFunc("GET /concepte/{concept}", conceptHandler)
	mux.HandleFunc("GET /abreviatures", basicPageHandler("Abreviatures"))
	mux.HandleFunc("GET /coneix", basicPageHandler("Coneix el diccionari"))
	mux.HandleFunc("GET /credits", basicPageHandler("Crèdits"))
	mux.HandleFunc("GET /presentacio", basicPageHandler("Presentació"))

	// Serve static files individually to avoid exposing directory listings.
	// Minified asset URLs include a content hash query parameter to invalidate
	// browser caches when their contents change.
	mux.Handle("GET /css/main.min.css", stylesheet)
	mux.Handle("GET /js/search.min.js", searchScript)
	publicFiles := http.FileServer(http.Dir("public/"))
	// Change the image URL manually when replacing a logo or favicon.
	images := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		publicFiles.ServeHTTP(w, r)
	})
	mux.Handle("GET /img/by-nc-sa.svg", images)
	mux.Handle("GET /img/uab.svg", images)
	mux.Handle("GET /favicon.ico", images)
	mux.Handle("GET /opensearch.xml", publicFiles)
	mux.Handle("GET /robots.txt", publicFiles)

	// Handle legacy /cerca URL by redirecting to the homepage.
	// This ensures that old bookmarks and search engine links continue to work.
	mux.HandleFunc("GET /cerca", func(w http.ResponseWriter, r *http.Request) {
		redirectURL := "/"
		if r.URL.RawQuery != "" {
			redirectURL = "/?" + r.URL.RawQuery
		}
		http.Redirect(w, r, redirectURL, http.StatusMovedPermanently)
	})

	// Custom HTML 404 for unmatched GET paths (registered last among path patterns).
	mux.HandleFunc("GET /{path...}", notFoundHandler)

	return mux
}

func main() {
	// Load the dictionary data from the gzipped JSON file.
	// This populates AllEntries, PhrasesMap, ConceptsByFirstLetter,
	// ConceptLetters, and EntriesByConceptSlug.
	err := loadDataFromFile("data.json.gz")
	if err != nil {
		log.Fatalf("Failed to load data: %v", err)
	}

	log.Printf("Loaded %d entries, covering %d initial letters.",
		len(AllEntries), len(ConceptsByFirstLetter))

	// Hash the minified assets so asset URLs change only when their contents do.
	stylesheet = loadAsset("public/css/main.min.css", "text/css")
	searchScript = loadAsset("public/js/search.min.js", "application/javascript")

	initTemplates()

	serverAddress := getServerAddress()
	server := &http.Server{
		Addr:         serverAddress,
		Handler:      newMux(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	log.Printf("Server started at http://localhost%s/", serverAddress)
	log.Fatal(server.ListenAndServe())
}
