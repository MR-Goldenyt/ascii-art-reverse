package core

import (
	"fmt"
	"os"
	"strings"
)

func ParseRecursive(args []string, opts RenderOptions) (RenderOptions, error) {
	if len(args) == 0 {
		return opts, nil
	}

	arg := args[0]

	if strings.HasPrefix(arg, "--reverse=") {
		if len(args) > 1 || len(os.Args[1:]) > 1 {
			return opts, fmt.Errorf("invalid format")
		}

		opts.ReversePath = strings.TrimPrefix(arg, "--reverse=")
		opts.IsReverse = true
		return opts, nil // Stop recursion immediately
	}

	if strings.HasPrefix(arg, "--output=") {
		if opts.HasOutput {
			return opts, fmt.Errorf("output flag used twice")
		}
		opts.OutputPath = strings.TrimPrefix(arg, "--output=")
		opts.HasOutput = true
		return ParseRecursive(args[1:], opts)
	}

	if strings.HasPrefix(arg, "--color=") {
		colorCode := GetColorCode(strings.TrimPrefix(arg, "--color="))

		// If there are at least 2 words left after this flag,
		// the first one is the Target, the last one is the InputString.
		if len(args) > 2 && !strings.HasPrefix(args[1], "--") {
			opts.Mappings = append(opts.Mappings, ColorMapping{
				SubStr:    args[1],
				ColorCode: colorCode,
			})
			return ParseRecursive(args[2:], opts)
		}

		// Otherwise, color the whole string (Global Color)
		if opts.HasGlobalColor {
			return opts, fmt.Errorf("global color used twice")
		}
		opts.Mappings = append(opts.Mappings, ColorMapping{SubStr: "", ColorCode: colorCode})
		opts.HasGlobalColor = true
		return ParseRecursive(args[1:], opts)
	}

	// Positional arguments (InputString then Banner)
	if opts.InputString == "" {
		opts.InputString = arg
	} else if opts.BannerName == "" || opts.BannerName == "standard" {
		opts.BannerName = arg
	}

	return ParseRecursive(args[1:], opts)
}

func RunReverse(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}

	// Clean input: handle Windows/Unix and remove trailing $ symbols
	rawLines := strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n")
	var inputLines []string
	maxLen := 0
	for i := 0; i < 8 && i < len(rawLines); i++ {
		line := strings.TrimSuffix(rawLines[i], "$")
		if len(line) > maxLen {
			maxLen = len(line)
		}
		inputLines = append(inputLines, line)
	}

	if len(inputLines) < 8 {
		return "", fmt.Errorf("invalid format: file must have 8 lines")
	}

	// Pre-load banners for speed (standard, shadow, thinkertoy)
	banners := []string{"standard", "shadow", "thinkertoy"}
	for _, bName := range banners {
		fontLines := LoadBanner(bName)
		if fontLines == nil {
			continue
		}

		result, success := fastMatch(inputLines, fontLines, maxLen)
		if success {
			return result, nil
		}
	}

	return "", fmt.Errorf("could not detect matching font")
}

func fastMatch(input []string, fontLines []string, maxLen int) (string, bool) {
	var result strings.Builder
	currentPos := 0

	for currentPos < maxLen {
		found := false
		// printable ASCII range 32-126
		for charCode := 32; charCode <= 126; charCode++ {
			idx := charCode - 32
			start := idx*9 + 1
			
			// Efficiency: calculate width once
			charWidth := len(fontLines[start])
			if charWidth == 0 && charCode != 32 { continue }
            if charCode == 32 { charWidth = 6 } // Default width for space if empty

			if currentPos+charWidth <= maxLen {
				match := true
				for i := 0; i < 8; i++ {
					fontRow := fontLines[start+i]
					inputPart := ""
					if currentPos+len(fontRow) <= len(input[i]) {
						inputPart = input[i][currentPos : currentPos+len(fontRow)]
					} else {
						// Pad with spaces if input line is shorter
						inputPart = input[i][currentPos:]
						inputPart += strings.Repeat(" ", len(fontRow)-len(inputPart))
					}

					if inputPart != fontRow {
						match = false
						break
					}
				}

				if match {
					result.WriteByte(byte(charCode))
					currentPos += charWidth
					found = true
					break
				}
			}
		}
		if !found {
			return "", false
		}
	}
	return result.String(), true
}

func IsFont(s string) bool {
	s = strings.ToLower(s)
	return s == "standard" || s == "shadow" || s == "thinkertoy"
}

func UsageMessage(exitCode int) {
	message := `Usage: go run . [OPTION] [STRING] [BANNER]

Options:
  --color=<color>       Colors a substring or the whole string.
  --output=<file.txt>   Saves the result to a text file.
  --reverse=<file.txt>  Reverses ASCII art back to text.

Supported Banners:
  standard (default), shadow, thinkertoy

Examples:
  go run . "hello"
  go run . --color=red "ll" "hello"
  go run . --output=test.txt "hello" shadow
  go run . --reverse=art.txt`

	fmt.Println(message)
	os.Exit(exitCode)
}

func ValidateString(segments []string, fontLines []string) bool {
	for _, seg := range segments {
		for _, r := range seg {
			if r < 32 || r > 126 {
				fmt.Printf("Error: character %q is not supported\n", r)
				return false
			}
		}
	}
	if len(fontLines) < 855 { // 95 chars * 9 lines
		fmt.Println("Error: font file is corrupted or incomplete")
		return false
	}
	return true
}

func SplitSegments(input string) []string {
	// Replaces literal \n with actual newlines then splits
	input = strings.ReplaceAll(input, "\\n", "\n")
	return strings.Split(input, "\n")
}