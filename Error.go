package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

func SanitizeEmail(input string) (string, error) {
	sanitized := strings.TrimSpace(input)
	if !emailRegex.MatchString(sanitized) {
		return "", errors.New("invalid email address format")
	}
	return sanitized, nil
}

func main() {
	tests := []string{
		"   user@example.com   ",
		"test.name+alias@domain.co.uk ",
		"invalid-email",
		"  @missinguser.com ",
		"spaces in @ middle.com",
	}

	for _, input := range tests {
		result, err := SanitizeEmail(input)
		if err != nil {
			fmt.Printf("Input: %-25q -> Error: %v\n", input, err)
		} else {
			fmt.Printf("Input: %-25q -> Sanitized: %q\n", input, result)
		}
	}
}
