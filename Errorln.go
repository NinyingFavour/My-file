package main

import (
	"errors"
	"fmt"
	"os"
)

type Config struct {
	Port int
}

type CustomValidationError struct {
	Field string
}

func (e *CustomValidationError) Error() string {
	return fmt.Sprintf("invalid value for field: %s", e.Field)
}

func ParseConfig(filename string) (*Config, error) {
	if filename == "missing.json" {
		return nil, fmt.Errorf("parsing failed: %w", os.ErrNotExist)
	}

	if filename == "invalid.json" {
		valErr := &CustomValidationError{Field: "Port"}
		return nil, fmt.Errorf("parsing failed: %w", valErr)
	}

	return &Config{Port: 8080}, nil
}

func main() {
	// errors.Is check
	_, err1 := ParseConfig("missing.json")
	if errors.Is(err1, os.ErrNotExist) {
		fmt.Println("Matched sentinel error: File does not exist")
	}

	// errors.As check
	_, err2 := ParseConfig("invalid.json")
	var customErr *CustomValidationError
	if errors.As(err2, &customErr) {
		fmt.Printf("Matched custom error: Invalid field '%s'\n", customErr.Field)
	}
}
