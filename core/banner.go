package core

import (
	"os"
	"strings"
)

func LoadBanner(name string) []string {
	content, err := os.ReadFile("banner/" + strings.ToLower(name) + ".txt")
	if err != nil {
		return nil
	}
	// Split by newline and handle Windows \r\n if necessary
	return strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n")
}