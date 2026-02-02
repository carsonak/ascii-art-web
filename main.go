package main

import (
    "fmt"
    "net/http"
    "log"
    "html/template"
    "strings"

    "ascii-art-web/ascii"
)

func main() {
	fmt.Println("Starting Ascii art web server")
	fmt.Println("open browser and got to: http://localhost:8080")
	// setup our routes(url paths to functions)
	setupRoutes()
// http.ListenAndServe - starts the server on port 8080
//log.Fatal logs any error and stops the program
//nil means use default settings
	log.Fatal(http.ListenAndServe(":8080",nil))
}
	//func to setup urls
func setupRoutes() {
		 // Line 25: When someone visits "/" (home page), run homeHandler function
    http.HandleFunc("/", homeHandler)
    
    // Line 27: When someone visits "/ascii-art", run asciiHandler function
    http.HandleFunc("/ascii-art", asciiHandler)
	}
func homeHandler(w http.ResponseWriter, r *http.Request){
	// Line 1-4: Only allow GET requests for home page
    if r.Method != http.MethodGet {
        // Send 405 Method Not Allowed error
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }
    
    // Line 6-9: Only respond to exact root path
    if r.URL.Path != "/" {
        // Send 404 Not Found error
        http.NotFound(w, r)
        return
    }
    
    // Line 11-16: Load HTML template from file
    tmpl, err := template.ParseFiles("templates/index.html")
    if err != nil {
        // If template file not found, send 404
        http.Error(w, "Template not found", http.StatusNotFound)
        return
    }
    
    // Line 18-19: Execute template with no data (empty form)
    err = tmpl.Execute(w, nil)
    if err != nil {
        // If template rendering fails, send 500 error
        http.Error(w, "Internal server error", http.StatusInternalServerError)
    }
}

func asciiHandler(w http.ResponseWriter, r *http.Request){
	 /*
    This function:
    1. Receives form data (text and banner)
    2. Calls GenerateAsciiArt() function
    3. Shows result or error
    */
    
    // Step 1: Only allow POST requests (form submission)
    if r.Method != http.MethodPost{
        http.Error(w, "Please use the form to submit", 405)
        return
    }
	// Step 2: Get the form data
    // This reads what user typed in the form
    r.ParseForm()
    text := strings.TrimSpace(r.FormValue("text"))
    banner := r.FormValue("banner")
    
    // Step 3: Show what we received (for debugging)
    fmt.Printf("User submitted: text='%s', banner='%s'\n", text, banner)
    
    // Step 4: Basic validation
    if text == "" {
        http.Error(w, "Please enter some text", 400)
        return
    }
    
    if banner == "" {
        http.Error(w, "Please select a banner style", 400)
        return
    }
	 // Step 5: Check for bad characters
    for i, char := range text {
        if char < 32 || char > 126 {
            if char != '\n' && char != '\r' {
                http.Error(w, 
                    fmt.Sprintf("Invalid character at position %d: '%c'", i+1, char), 
                    400)
                return
            }
        }
    }
    
    // Step 6: GENERATE THE ASCII ART! 🎉
    // This calls our simple GenerateAsciiArt() function
    asciiArt, err := ascii.GenerateAsciiArt(text, banner)
    
    // Step 7: Check if there was an error
    if err != nil {
        // Check what type of error
        if strings.Contains(err.Error(), "not found") {
            http.Error(w, err.Error(), 404)  // Banner file not found
        } else {
            http.Error(w, err.Error(), 500)  // Other error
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

}
// Helper function to show result page
func showResultPage(w http.ResponseWriter, data map[string]string) {
    tmpl, err := template.ParseFiles("templates/index.html")
    if err != nil {
        // If no template, show simple result
       http.Error(w, "error:",http.StatusMethodNotAllowed)
        return
    }
    
    tmpl.Execute(w, data)
}
