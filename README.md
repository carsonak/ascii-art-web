# ASCII Art Web

A web-based version of the ASCII Art Generator.
This application provides a graphical user interface (GUI) where users can input text,
select a banner style, and instantly see the rendered ASCII art.

## Authors

| | |
| --- | --- |
| **Andrew Kihara** | [carsoniskihara@gmail.com](carsoniskihara@gmail.com) |
| **Stephen Jacob** | [stephenjacob815@gmail.com](stephenjacob815@gmail.com) |
| **Ryan Kikayi** | [kikayiryannkim@gmail.com](kikayiryannkim@gmail.com) |

## Features

* **Web Interface**: A clean, responsive UI built with HTML and CSS for easy interaction.
* **Multiple Banner Styles**: Support for `standard`, `shadow`, and `thinkertoy` font styles.
* **Real-time Interaction**: An interactive form that processes text input via POST requests.
* **Error Handling**: Custom error pages for handling 404 (Not Found), 405 (Method Not Allowed), and 400 (Bad Request) status codes.
* **Input Validation**: Ensures only printable ASCII characters are processed.

## Project Structure

```text
.
├── ascii/
│   ├── generator.go      # Orchestrates parsing and rendering logic
│   ├── render.go         # Core algorithm for stitching ASCII runes
│   └── retrieval.go      # File I/O for loading banner files
├── banners/
│   ├── shadow.txt        # Shadow font definition
│   ├── standard.txt      # Standard font definition
│   └── thinkertoy.txt    # Thinkertoy font definition
├── static/
│   ├── app.js            # Optional client-side enhancements
│   └── style.css         # UI styling
├── templates/
│   └── index.html        # Main web template
├── main.go               # Server setup, routing, and HTTP handlers
└── main_test.go          # Integration tests for HTTP handlers

```

## Getting Started

### Prerequisites

* [Go 1.24+](https://go.dev/dl/)

### Running the Server

1. Clone the repository and navigate to the project folder.
2. Run the server:

```bash
go run .
```

3. Open your browser and navigate to: [http://localhost:8080](http://localhost:8080)

## Usage

1. **Enter Text**: Type your message in the text area. You can use multiple lines.
2. **Select Banner**: Choose between `standard`, `shadow`, or `thinkertoy` from the dropdown menu.
3. **Generate**: Click the "Generate" button. The server will process your request and display the result in the output box below.

## Implementation Details

### HTTP Handlers (`main.go`)

* **`homeHandler`**: Handles `GET` requests to the root path (`/`) and serves the initial HTML form.
* **`asciiHandler`**: Handles `POST` requests at `/ascii-art`. It retrieves the form data, validates the input, calls the rendering engine, and returns the finished art to the template.

### Core Logic (`/ascii`)

The backend logic is decoupled into a package called `ascii`. It reads the requested banner file from the `banners/` directory and maps each character to its 8-line representation before "stitching" them together horizontally.

## Testing

The project includes unit tests for the ASCII logic and integration tests for the web server handlers.

Run the tests using:

```bash
go test ./...
```
