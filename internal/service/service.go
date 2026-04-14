package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Convert converts text to Morse code and back.
func Convert(data string) string {
	data = strings.TrimSpace(data)

	// If there are dots or dashes, it's Morse code.
	if strings.Contains(data, ".") || strings.Contains(data, "-") {
		return morse.ToText(data)
	}

	// Otherwise, it's regular text.
	return morse.ToMorse(data)
}