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
		 // Line 25: When someone visits "/" (home page), run homeHandler function
    http.HandleFunc("/", homeHandler)
    
    // Line 27: When someone visits "/ascii-art", run asciiHandler function
    http.HandleFunc("/ascii-art", asciiHandler)
	}
func homeHandler(w http.ResponseWriter, r *http.Request){
    if r.Method != http.MethodGet {
        // Send 405 Method Not Allowed error
        renderError(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }
    
    if r.URL.Path != "/" {
        // Send 404 Not Found error
        renderError(w, "Page not found", http.StatusNotFound)
        return
    }
    
    tmpl, err := template.ParseFiles("templates/index.html")
    if err != nil {
        // If template file not found, send 404
        renderError(w, "Template not found", http.StatusNotFound)
        return
    }
    
    err = tmpl.Execute(w, nil)
    if err != nil {
        // If template rendering fails, send 500 error
        renderError(w, "Internal server error", http.StatusInternalServerError)
    }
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

func asciiHandler(w http.ResponseWriter, r *http.Request){
	
    if r.Method != http.MethodPost{
        renderError(w, "Method not allowed.Please use POST", http.StatusMethodNotAllowed)
        return
    }
    // This reads what user typed in the form
    err:=r.ParseForm()
    if err != nil {
        renderError(w, "Bad request:Could not parse form data", http.StatusBadRequest)
        return
    }
    text := r.FormValue("text")
    text = strings.ReplaceAll(text, "\r\n", "\n")
    text = strings.ReplaceAll(text, "\r", "\n")
    text = strings.TrimSpace(text)
    banner := r.FormValue("banner")
    
    // // Step 3: Show what we received (for debugging)
    // fmt.Printf("User submitted: text='%s', banner='%s'\n", text, banner)
    
    // Step 4: Basic validation
    if text == "" {
        renderError(w, "Please enter some text", http.StatusBadRequest)
        return
    }
    
    if banner == "" {
        renderError(w, "Please select a banner style", http.StatusBadRequest)
        return
    }
	 // Step 5: Check for bad characters
    for i, char := range text {
        if char == '\n'{
            continue
        }
        if char < 32 || char > 126 {
            
                renderError(w, 
                    fmt.Sprintf("Invalid character at position %d: '%c'", i+1, char), 
                    http.StatusBadRequest)
                return
            
        }
    }
    
    // Step 6: GENERATE THE ASCII ART! 🎉
    // This calls our simple GenerateAsciiArt() function
    asciiArt, err := ascii.GenerateAsciiArt(text, banner)
    
    // Step 7: Check if there was an error
    if err != nil {
        // Check what type of error
        if strings.Contains(err.Error(), "not found") {
            renderError(w, err.Error(), http.StatusNotFound)  // Banner file not found
        } else {
            renderError(w, err.Error(), http.StatusInternalServerError)  // Other error
        }
        return
    }
	 // Step 8: Prepare data to show in template
    data := map[string]string{
        "Text":   text,
        "Banner": banner,
        "Art":    asciiArt,
    }
    showResultPage(w, data)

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
        // If no template, show simple result
       renderError(w, "error:",http.StatusNotFound)
        return
    }
    
    err=tmpl.Execute(w, data)
      if err != nil {
        renderError(w, "Internal server error", http.StatusInternalServerError)
    }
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

func renderError(w http.ResponseWriter, message string, status int) {
    w.WriteHeader(status)

    data := map[string]string{
        "Error":  message,
        "Status": fmt.Sprint(status),
    }

    tmpl, err := template.ParseFiles("templates/index.html")
    if err != nil {
        http.Error(w, message, status)
        return
    }

    tmpl.Execute(w, data)
}