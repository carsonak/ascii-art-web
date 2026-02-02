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
	 // Serve CSS & JS
    fs := http.FileServer(http.Dir("static"))
    http.Handle("/static/", http.StripPrefix("/static/", fs))
}

// Handle root URL "/"
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		renderError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/" {
		renderError(w, "Page not found", http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		renderError(w, "Template not found", http.StatusNotFound)
		return
	}

	err = tmpl.Execute(w, nil)
	if err != nil {
		renderError(w, "Internal server error", http.StatusInternalServerError)
	}
}

// Handle request to generate ascii art
func asciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderError(w, "Please use the form to submit", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		renderError(w, "Bad request:Could not parse form data", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	text = strings.ReplaceAll(text, "\r\n", "\n")
    text = strings.ReplaceAll(text, "\r", "\n")
    text = strings.TrimSpace(text)
	banner := r.FormValue("banner")

	if text == "" {
		renderError(w, "Please enter some text", http.StatusBadRequest)
		return
	}

	if banner == "" {
		renderError(w, "Please select a banner style", http.StatusBadRequest)
		return
	}

	for i, char := range text {
		if char == '\n' {
            continue
        }
		if (char < 32 || char > 126) && char != '\n' && char != '\r' {
			renderError(w,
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
			renderError(w, err.Error(), http.StatusNotFound)
		} else {
			renderError(w, err.Error(), http.StatusInternalServerError)
		}

		return
	}
  // ✅ Return ASCII text only
    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    fmt.Fprint(w, asciiArt)
	// data := map[string]string{
	// 	"Text":   text,
	// 	"Banner": banner,
	// 	"Art":    asciiArt,
	// }
	// showResultPage(w, data)
}

// // Helper function to show result page
// func showResultPage(w http.ResponseWriter, data map[string]string) {
// 	tmpl, err := template.ParseFiles("templates/index.html")
// 	if err != nil {
// 		renderError(w, "error:", http.StatusMethodNotAllowed)
// 		return
// 	}

// 	err = tmpl.Execute(w, data)
// 	if err != nil {
// 		renderError(w, "Internal server error", http.StatusInternalServerError)
// 	}
// }

func renderError(w http.ResponseWriter, message string, status int) {
    w.WriteHeader(status)

    data := map[string]string{
        "Error":  message,
        "Status": fmt.Sprint(status),
    }

    tmpl, err := template.ParseFiles("templates/index.html")
    if err != nil {
        renderError(w, message, status)
        return
    }

    tmpl.Execute(w, data)
}