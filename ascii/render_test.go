package ascii

import "testing"

func TestRenderAsciiArt(t *testing.T) {
	letterMap := map[rune][]string{
		' ': {"0  ", "1  ", "2  ", "3  ", "4  ", "5  ", "6  ", "7  "},
		'H': {"0H ", "1H ", "2H ", "3H ", "4H ", "5H ", "6H ", "7H "},
		'e': {"0e ", "1e ", "2e ", "3e ", "4e ", "5e ", "6e ", "7e "},
		'o': {"0o ", "1o ", "2o ", "3o ", "4o ", "5o ", "6o ", "7o "},
		'h': {"0h ", "1h ", "2h ", "3h ", "4h ", "5h ", "6h ", "7h "},
		'@': {"0@ ", "1@ ", "2@ ", "3@ ", "4@ ", "5@ ", "6@ ", "7@ "},
		'_': {"0_ ", "1_ ", "2_ ", "3_ ", "4_ ", "5_ ", "6_ ", "7_ "},
		'0': {"00 ", "10 ", "20 ", "30 ", "40 ", "50 ", "60 ", "70 "},
		'?': {"0? ", "1? ", "2? ", "3? ", "4? ", "5? ", "6? ", "7? "},
	}

	t.Run("empty input", func(t *testing.T) {
		input := ""
		expected := ""

		output := RenderAsciiArt(input, letterMap)

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}
	})

	t.Run("newline", func(t *testing.T) {
		input := "\n"
		expected := "\n"

		output := RenderAsciiArt(input, letterMap)

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}

		input = "\n\n"
		expected = "\n\n"

		output = RenderAsciiArt(input, letterMap)

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}
	})

	t.Run("space", func(t *testing.T) {
		input := " "
		expected := "0  \n1  \n2  \n3  \n4  \n5  \n6  \n7  \n"

		output := RenderAsciiArt(input, letterMap)

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}
	})

	t.Run("single character", func(t *testing.T) {
		input := "e"
		expected := "0e \n1e \n2e \n3e \n4e \n5e \n6e \n7e \n"

		output := RenderAsciiArt(input, letterMap)

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}
	})

	t.Run("sequence of characters", func(t *testing.T) {
		input := "@_@"
		expected := "0@ 0_ 0@ \n" +
			"1@ 1_ 1@ \n" +
			"2@ 2_ 2@ \n" +
			"3@ 3_ 3@ \n" +
			"4@ 4_ 4@ \n" +
			"5@ 5_ 5@ \n" +
			"6@ 6_ 6@ \n" +
			"7@ 7_ 7@ \n"

		output := RenderAsciiArt(input, letterMap)

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}
	})

	t.Run("sandwiched newline", func(t *testing.T) {
		input := "0\nh"
		expected := "00 \n10 \n20 \n30 \n40 \n50 \n60 \n70 \n" +
			"0h \n1h \n2h \n3h \n4h \n5h \n6h \n7h \n"

		output := RenderAsciiArt(input, letterMap)

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}

		input = "0\n\nh"
		expected = "00 \n10 \n20 \n30 \n40 \n50 \n60 \n70 \n" +
			"\n" +
			"0h \n1h \n2h \n3h \n4h \n5h \n6h \n7h \n"

		output = RenderAsciiArt(input, letterMap)

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}
	})

	t.Run("unknown character", func(t *testing.T) {
		input := "©"
		expected := "0? \n1? \n2? \n3? \n4? \n5? \n6? \n7? \n"

		output := RenderAsciiArt(input, letterMap)

		if output != expected {
			t.Errorf("Expected:\n%q\nOutput:\n%q\n", expected, output)
		}
	})
}
