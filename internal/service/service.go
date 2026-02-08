package service

import (
	"Final-6/final-6/pkg/morse"
	"strings"
)

func Convert(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", nil
	}
	morseToTextResult := morse.ToText(input)
	if morseToTextResult != "" && morseToTextResult != input {
		return morseToTextResult, nil
	}
	return morse.ToMorse(input), nil
}
