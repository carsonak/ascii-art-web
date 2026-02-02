package ascii

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// this function takes a text and banner and return the ascii
func GenerateAsciiArt(text, bannerFile string) (string, error) {
	// check if text is empty
	banner, _ := strings.CutSuffix(filepath.Base(bannerFile), ".txt")
	// check if banner file exists
	if _, err := os.Stat(bannerFile); os.IsNotExist(err) {
		// File doesn't exist
		return "", fmt.Errorf("Banner '%s' not found", banner)
	}

	letterMap, err := RetrieveArt(bannerFile)
	if err != nil {
		return "", fmt.Errorf("Failed to load banner: %v", err)
	}

	result := RenderAsciiArt(text, letterMap)
	// Step 7: Return the ASCII art
	return result, nil
}
