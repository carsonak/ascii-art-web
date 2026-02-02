package main

import (
	"fmt"
	"os"
	"strings"

	"ascii-art-web/ascii"
)

func main() {
	// handle input
	if len(os.Args) < 2 {
		return
	}

	input := strings.Join(os.Args[1:], " ")

	// load the ascii standard.txt file
	file_name := "standard.txt"
	letterMap, err := ascii.RetrieveArt(file_name)
	if err != nil {
		fmt.Println("Failed to load file: ", err)
		return
	}

	// rendering the Art
	result := ascii.RenderAsciiArt(input, letterMap)
	fmt.Print(result)
}
