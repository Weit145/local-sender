package domain

import (
	"errors"
	"testing"
)

func TestValidateMessage(t *testing.T) {
	t.Parallel()

	invalid := []struct {
		name string
		text string
	}{
		{name: "empty", text: ""},
		{name: "spaces and tabs", text: "   \t  "},
		{name: "carriage return", text: "hello\rworld"},
		{name: "newline", text: "hello\nworld"},
		{name: "crlf", text: "hello\r\nworld"},
	}

	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateMessage(tt.text); !errors.Is(err, ErrInvalidMessage) {
				t.Fatalf("ValidateMessage(%q) error = %v, want %v", tt.text, err, ErrInvalidMessage)
			}
		})
	}

	valid := []struct {
		name string
		text string
	}{
		{name: "plain text", text: "hello"},
		{name: "cyrillic", text: "привет, мир"},
	}

	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateMessage(tt.text); err != nil {
				t.Fatalf("ValidateMessage(%q): %v", tt.text, err)
			}
		})
	}
}
