package core

import (
	"fmt"
	"os"
	"strings"
)

func RenderArt(segments []string, opts RenderOptions, fontLines []string) {
	var out strings.Builder

	// Identify the global color if one was set (SubStr is empty)
	var globalColor string
	for _, m := range opts.Mappings {
		if m.SubStr == "" {
			globalColor = m.ColorCode
			break
		}
	}

	for _, seg := range segments {
		if seg == "" {
			out.WriteByte('\n')
			continue
		}

		for row := 0; row < 8; row++ {
			for pos := 0; pos < len(seg); {
				matched := false

				// Try to match specific substrings in Mappings
				for _, m := range opts.Mappings {
					if m.SubStr != "" && strings.HasPrefix(seg[pos:], m.SubStr) {
						for j := 0; j < len(m.SubStr); j++ {
							writeChar(&out, int(seg[pos+j]), row, m.ColorCode, fontLines)
						}
						pos += len(m.SubStr)
						matched = true
						break
					}
				}

				if !matched {
					// Apply global color (if any) or default
					writeChar(&out, int(seg[pos]), row, globalColor, fontLines)
					pos++
				}
			}
			out.WriteByte('\n')
		}
	}

	result := out.String()
	if opts.OutputPath != "" {
		os.WriteFile(opts.OutputPath, []byte(result), 0644)
	} else {
		fmt.Print(result)
	}
}

func writeChar(sb *strings.Builder, char int, row int, color string, fontLines []string) {
	idx := char - 32
	// Safety check to ensure we don't index out of the font slice
	if idx < 0 || idx*9+(row+1) >= len(fontLines) {
		return
	}
	line := fontLines[idx*9+(row+1)]
	if color != "" {
		sb.WriteString(color + line + "\033[0m")
	} else {
		sb.WriteString(line)
	}
}