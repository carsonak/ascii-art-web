package ascii

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const charHeight = 8

func runeArt(r rune, lineBreak string, strB *strings.Builder) {
	for i := range charHeight {
		strB.WriteRune(r)
		strB.WriteString(strconv.Itoa(i))
		strB.WriteString(lineBreak)
	}
}

func generateBanner(from, to rune) string {
	var strB strings.Builder

	for r := from; r <= to; r++ {
		runeArt(r, " \n", &strB)
		strB.WriteByte('\n')
	}

	return strB.String()
}

func TestGenerateAsciiArt(t *testing.T) {
	firstChar := ' '
	lastChar := '~'
	tmpDir := t.TempDir()
	fontPath := filepath.Join(tmpDir, "standard.txt")

	// Write fake font
	err := os.WriteFile(fontPath, []byte(generateBanner(firstChar, lastChar)), 0o644)
	if err != nil {
		t.Fatalf("could not write to temporary file: %v", err)
	}

	t.Run("each character", func(t *testing.T) {
		for r := firstChar; r <= lastChar; r++ {
			t.Run(string(r), func(t *testing.T) {
				out, err := GenerateAsciiArt(string(r), fontPath)
				if err != nil {
					t.Fatalf("failed to generate: %v", err)
				}

				expected := strings.Builder{}

				runeArt(r, " \n", &expected)

				if out != expected.String() {
					t.Fatalf("expected %q\ngot %q", expected.String(), out)
				}
			})
		}
	})

	t.Run("all characters on one line", func(t *testing.T) {
		var input strings.Builder
		for r := firstChar; r <= lastChar; r++ {
			input.WriteRune(r)
		}

		out, err := GenerateAsciiArt(input.String(), fontPath)
		if err != nil {
			t.Fatalf("failed to generate: %v", err)
		}

		expected := strings.Builder{}

		for i := range charHeight {
			for r := firstChar; r <= lastChar; r++ {
				expected.WriteRune(r)
				expected.WriteString(strconv.Itoa(i))
				expected.WriteString(" ")

			}

			expected.WriteByte('\n')
		}

		if out != expected.String() {
			t.Fatalf("expected %q\ngot %q", expected.String(), out)
		}
	})

	t.Run("empty input", func(t *testing.T) {
		input := ""
		expected := ""

		output, err := GenerateAsciiArt(input, fontPath)
		if err != nil {
			t.Fatalf("failed to generate: %v", err)
		}

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}
	})

	t.Run("back-slash n", func(t *testing.T) {
		input := `\n`
		expected := "\n"

		output, err := GenerateAsciiArt(input, fontPath)
		if err != nil {
			t.Fatalf("failed to generate: %v", err)
		}

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}

		input = `\n\n`
		expected = "\n\n"

		output, err = GenerateAsciiArt(input, fontPath)
		if err != nil {
			t.Fatalf("failed to generate: %v", err)
		}

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}
	})

	t.Run("newline", func(t *testing.T) {
		input := "\n"
		expected := "\n"

		output, err := GenerateAsciiArt(input, fontPath)
		if err != nil {
			t.Fatalf("failed to generate: %v", err)
		}

		t.Run("newline", func(t *testing.T) {
			input := "\n"
			expected := "\n"

			output, err := GenerateAsciiArt(input, fontPath)
			if err != nil {
				t.Fatalf("failed to generate: %v", err)
			}

			if output != expected {
				t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
			}

			input = "\n\n"
			expected = "\n\n"

			output, err = GenerateAsciiArt(input, fontPath)
			if err != nil {
				t.Fatalf("failed to generate: %v", err)
			}

			if output != expected {
				t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
			}
		})
		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}

		input = "\n\n"
		expected = "\n\n"

		output, err = GenerateAsciiArt(input, fontPath)
		if err != nil {
			t.Fatalf("failed to generate: %v", err)
		}

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}
	})

	t.Run("unknown character", func(t *testing.T) {
		input := "©"
		expected := "?0 \n?1 \n?2 \n?3 \n?4 \n?5 \n?6 \n?7 \n"

		output, err := GenerateAsciiArt(input, fontPath)
		if err != nil {
			t.Fatalf("failed to generate: %v", err)
		}

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}
	})
}
