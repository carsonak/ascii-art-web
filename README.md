# ASCII Art Generator

A command-line interface (CLI) tool written in Go that converts standard text strings
into banner-style ASCII art using a font definition file.
This project demonstrates structured file parsing, rune-based text processing and
efficient string manipulation.

## Features

* **Custom Font Parsing:** Dynamically loads and parses ASCII font definitions from text files.
* **Multi-line Support:** Correctly handles newline characters (`\n`) in input strings.
* **Robust Error Handling:** Safely manages file I/O operations and missing arguments.
* **Unit Testing:** Includes a comprehensive test suite for parsing and rendering logic.

## Project Structure

```text
.
├── main.go             # Entry point: handles CLI arguments and orchestration
├── retrieval.go        # Logic for parsing the standard.txt font file
├── render.go           # Core rendering algorithm
├── standard.txt        # ASCII font definition data
├── *_test.go           # Unit tests for respective modules
└── go.mod              # Module definition
```

## Getting Started

### Prerequisites

* [Go 1.24+](https://go.dev/dl/)

### Installation

Clone the repository and navigate to the project directory:

```bash
git clone <repository-url>
cd ascii-art
```

### Usage

Run the program using `go run .` followed by your input text string.

```bash
$ go run . "Hello World"
 _    _          _   _                __          __                 _       _
| |  | |        | | | |               \ \        / /                | |     | |
| |__| |   ___  | | | |   ___          \ \  /\  / /    ___    _ __  | |   __| |
|  __  |  / _ \ | | | |  / _ \          \ \/  \/ /    / _ \  | '__| | |  / _` |
| |  | | |  __/ | | | | | (_) |          \  /\  /    | (_) | | |    | | | (_| |
|_|  |_|  \___| |_| |_|  \___/            \/  \/      \___/  |_|    |_|  \__,_|

```

To build a binary executable:

```bash
$ go build -o ascii-art
$ ./ascii-art "Go Language"
  _____                 _
 / ____|               | |
| |  __    ___         | |        __ _   _ __     __ _   _   _    __ _    __ _    ___
| | |_ |  / _ \        | |       / _` | | '_ \   / _` | | | | |  / _` |  / _` |  / _ \
| |__| | | (_) |       | |____  | (_| | | | | | | (_| | | |_| | | (_| | | (_| | |  __/
 \_____|  \___/        |______|  \__,_| |_| |_|  \__, |  \__,_|  \__,_|  \__, |  \___|
                                                  __/ |                   __/ |
                                                 |___/                   |___/
```

## Technical Overview

### 1. Font Retrieval (`retrieval.go`)

The program relies on `standard.txt`, which defines characters from ASCII 32 (` `) to 126 (`~`).
The parser reads this file and constructs a `map[rune][]string`.

* **Structure:** Each character acts as a key in the map.
* **Value:** The value is a slice of strings representing the character's visual height (fixed at 8 lines).
* **Logic:** The parser iterates through the file in blocks,
mapping every 8 lines of text to its corresponding sequential ASCII rune.

### 2. Rendering Algorithm (`render.go`)

The rendering engine converts the input string into the final output format.

* **Input Normalization:** The input string is processed to handle escaped newlines (`\n`) correctly.
* **Line Construction:** For every line of input text, the program iterates 8 times
(once for each row of the font height).
* **Concatenation:** Inside this loop, it retrieves the specific row slice for every character in
the string and appends them horizontally to a `strings.Builder`.
This effectively "stitches" the characters together row by row.

## Testing

The project includes an automated test suite (`main_test.go`, `render_test.go`, `retrieval_test.go`) covering CLI arguments, file parsing, and rendering output.

To run the tests:

```bash
go test -v ./...
```

## Test Coverage

* **Integration:** Verifies `main()` handles CLI arguments and `stdout` correctly.
* **Edge Cases:** Tests empty strings, missing arguments, and file loading errors.
* **Logic:** Validates that `RetrieveArt` and `RenderAsciiArt` produce expected outputs.
