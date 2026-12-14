package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

func main() {
	store, err := NewFavoritesStore(filepath.Join("data", "favoris.json"))
	if err != nil {
		log.Fatal(err)
	}

	apiHandler, err := NewAPIHandler(store)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/api/", apiHandler)
	mux.HandleFunc("/", serveIndex)
	mux.HandleFunc("/Css/style.css", serveAsset("Css/style.css"))
	mux.HandleFunc("/js/app.js", serveAsset("js/app.js"))
	mux.HandleFunc("/js/effets.js", serveAsset("js/effets.js"))

	const address = "127.0.0.1:8080"
	log.Printf("Anime Explorer disponible sur http://%s", address)
	log.Fatal(http.ListenAndServe(address, mux))
}

var pages = map[string]string{
	"/":           "home",
	"/index.html": "home",
	"/catalogue":  "collection",
	"/favoris":    "favoris",
	"/about":      "about",
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	page, found := pages[r.URL.Path]
	if !found {
		renderPage(w, http.StatusNotFound, "error", map[string]any{
			"Code":    http.StatusNotFound,
			"Message": "Cette page n'existe pas.",
		})
		return
	}
	renderPage(w, http.StatusOK, page, nil)
}

func renderPage(w http.ResponseWriter, status int, page string, data any) {
	tmpl, err := template.ParseFiles(
		filepath.Join("templates", "layout.html"),
		filepath.Join("templates", page+".html"),
	)
	if err != nil {
		log.Printf("template %s: %v", page, err)
		http.Error(w, "page indisponible", http.StatusInternalServerError)
		return
	}

	var buffer bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buffer, "layout", data); err != nil {
		log.Printf("template %s: %v", page, err)
		http.Error(w, "page indisponible", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buffer.WriteTo(w)
}

func serveAsset(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/"+path {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, path)
	}
}
