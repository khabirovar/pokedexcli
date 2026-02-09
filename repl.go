package main

import (
	"strings"
)

func cleanInput(text string) []string {
	words := make([]string, 0, len(strings.Fields(text)))
	for _, word := range strings.Fields(text) {
		word = strings.TrimSpace(word)
		word = strings.ToLower(word)
		words = append(words, word)
	}
	return words
}
