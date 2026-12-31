package main

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
)

// basicPageHandler returns an HTTP handler function for rendering basic static pages.
// It takes a title, which is used for both the page title and to set a corresponding
// boolean flag in the PageData struct. This flag determines which content block is
// rendered within the main template.
func basicPageHandler(title string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pageData := PageData{
			Title:        title,
			CanonicalURL: getCanonicalURL(r),
		}
		switch title {
		case "Crèdits":
			pageData.IsCreditsPage = true
		case "Coneix el diccionari":
			pageData.IsConeixPage = true
		case "Abreviatures":
			pageData.IsAbreviaturesPage = true
		case "Presentació":
			pageData.IsPresentacioPage = true
		default:
			// No-op
		}

		renderPage(w, pageData)
	}
}

// renderPage executes the main template and reports any rendering error.
func renderPage(w http.ResponseWriter, pageData PageData) {
	pageData.CSSVersion = stylesheet.version
	pageData.JSVersion = searchScript.version
	var buf bytes.Buffer
	err := MainTemplate.Execute(&buf, pageData)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	_, _ = w.Write(buf.Bytes())
}

// searchHandler handles requests for the homepage and search queries (GET /{$}).
// It processes the search query, search mode, and pagination from the URL parameters,
// retrieves the corresponding dictionary entries, and renders the results using the main template.
// If no query is provided, it displays the homepage.
//
// Additionally:
//   - Renders search results with proper pagination and sorting
//   - Page numbers are normalized (invalid values default to 1)
func searchHandler(w http.ResponseWriter, r *http.Request) {
	query, searchMode, pageNumber := searchParams(r)
	normalizedQuery := normalizeForSearch(query)
	if normalizedQuery == "" {
		query = ""
	}

	title := "Diccionari de Sinònims de Frases Fetes"
	if query != "" {
		title = fmt.Sprintf("Cerca «%s»", query)
	}

	pageData := PageData{
		IsHomepage:   true,
		SearchQuery:  query,
		SearchMode:   searchMode,
		SearchModes:  searchModes,
		Letters:      ConceptLetters,
		Title:        title,
		CurrentPage:  pageNumber,
		CanonicalURL: BaseCanonicalURL + searchURL(query, searchMode, pageNumber),
	}

	if normalizedQuery != "" {
		entries, total := getEntries(normalizedQuery, searchMode, pageNumber, DefaultPageSize)
		if pageNumber > 1 && len(entries) == 0 {
			// A bookmarked results page may disappear after a data update.
			http.Redirect(w, r, searchURL(query, searchMode, 1), http.StatusFound)
			return
		}
		pageData.PhrasesHTML = template.HTML(renderEntriesForSearch(entries))
		pageData.TotalPages = (total + DefaultPageSize - 1) / DefaultPageSize
		if pageNumber > 1 {
			pageData.PreviousPage = searchURL(query, searchMode, pageNumber-1)
		}
		if pageNumber < pageData.TotalPages {
			pageData.NextPage = searchURL(query, searchMode, pageNumber+1)
		}
	}

	renderPage(w, pageData)
}

// letterHandler handles requests for browsing dictionary entries by the first letter of a concept.
// It expects a URL path in the format /lletra/{letter}, where {letter} is a single uppercase letter (A-Z).
// If the letter is valid and has associated concepts, it renders a page with a list of those concepts.
//
// Additionally:
//   - Serves a 404 page for invalid letters or letters with no concepts
//   - Sorts concepts using the Catalan locale
func letterHandler(w http.ResponseWriter, r *http.Request) {
	letter := r.PathValue("letter")

	if len(letter) != 1 || letter[0] < 'A' || letter[0] > 'Z' {
		serveNotFound(w)
		return
	}

	if len(ConceptsByFirstLetter[letter]) == 0 {
		serveNotFound(w)
		return
	}

	pageData := PageData{
		Title:        fmt.Sprintf("Lletra %s", letter),
		IsLetterPage: true,
		Letter:       letter,
		LetterHTML:   template.HTML(renderConceptsByLetter(ConceptsByFirstLetter[letter])),
		CanonicalURL: getCanonicalURL(r),
	}

	renderPage(w, pageData)
}

// conceptHandler handles requests for displaying all phrases related to a specific concept.
// It expects a URL path in the format /concepte/{conceptSlug}, where {conceptSlug} is the
// URL-friendly version of the concept name. It retrieves all entries for that concept and
// renders them on a dedicated concept page.
//
// Additionally:
//   - Serves a 404 page if no entries found for the concept
//   - Sorts entries by accepció, antònim, and phrase
func conceptHandler(w http.ResponseWriter, r *http.Request) {
	slug := getConceptSlug(r.PathValue("concept"))
	entries := EntriesByConceptSlug[slug]
	if len(entries) == 0 {
		serveNotFound(w)
		return
	}

	pageData := PageData{
		Title:         getConceptTitle(entries[0].Concepte),
		IsConceptPage: true,
		Concept:       template.HTML(getConceptTitleHTML(entries[0].Concepte)),
		PhrasesHTML:   template.HTML(renderEntriesForConceptPage(entries)),
		CanonicalURL:  getCanonicalURL(r),
	}

	renderPage(w, pageData)
}

// notFoundHandler serves the custom HTML 404 page for unmatched GET routes.
func notFoundHandler(w http.ResponseWriter, _ *http.Request) {
	serveNotFound(w)
}

// serveNotFound renders a standard 404 Not Found error page.
func serveNotFound(w http.ResponseWriter) {
	var buf bytes.Buffer
	err := NotFoundTemplate.Execute(&buf, nil)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write(buf.Bytes())
}
