package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"

	"ascii-art-web/ascii"
)

func main() {
	fmt.Println("Starting Ascii art web server")
	fmt.Println("open browser and got to: http://localhost:8080")
	setupRoutes()
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// func to setup urls
func setupRoutes() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiHandler)
}

// Handle root URL "/"
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Template not found", http.StatusNotFound)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// Handle request to generate ascii art
func asciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Please use the form to submit", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Bad request:Could not parse form data", http.StatusBadRequest)
		return
	}

	text := strings.TrimSpace(r.FormValue("text"))
	banner := r.FormValue("banner")

	if text == "" {
		http.Error(w, "Please enter some text", http.StatusBadRequest)
		return
	}

	if banner == "" {
		http.Error(w, "Please select a banner style", http.StatusBadRequest)
		return
	}

	for i, char := range text {
		if (char < 32 || char > 126) && char != '\n' && char != '\r' {
			http.Error(w,
				fmt.Sprintf("Invalid character at position %d: '%c'", i+1, char),
				http.StatusBadRequest,
			)
			return
		}
	}

	asciiArt, err := ascii.GenerateAsciiArt(text, "banners/"+banner+".txt")
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			// Banner file not found
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}

		return
	}

	data := map[string]string{
		"Text":   text,
		"Banner": banner,
		"Art":    asciiArt,
	}
	showResultPage(w, data)
}

// Helper function to show result page
func showResultPage(w http.ResponseWriter, data map[string]string) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "error:", http.StatusMethodNotAllowed)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
