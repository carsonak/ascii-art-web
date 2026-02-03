package ascii

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Parse back-slash escaped characters like '\n'
func parseEscapes(text string) string {
	var out strings.Builder

	for i := 0; i < len(text); i++ {
		if text[i] != '\\' {
			out.WriteByte(text[i])
			continue
		}

		i++
		if i >= len(text) {
			out.WriteByte(text[i-1])
			break
		}

		switch text[i] {
		case '\\':
			out.WriteByte(text[i])
		case 'n':
			out.WriteByte('\n')
		default:
			out.WriteByte('\\')
			i--
		}
	}

	return out.String()
}

// Convert ascii text into art
func GenerateAsciiArt(text, bannerFile string) (string, error) {
	banner, _ := strings.CutSuffix(filepath.Base(bannerFile), ".txt")

	if _, err := os.Stat(bannerFile); os.IsNotExist(err) {
		return "", fmt.Errorf("Banner '%s' not found", banner)
	}

	letterMap, err := RetrieveArt(bannerFile)
	if err != nil {
		return "", fmt.Errorf("Failed to load banner: %v", err)
	}

	text = parseEscapes(text)
	result := RenderAsciiArt(text, letterMap)
	return result, nil
}
