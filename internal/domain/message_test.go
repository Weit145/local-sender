package domain

import (
	"errors"
	"strings"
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
		{name: "blank lines", text: "\r\n \n"},
		{name: "too long", text: strings.Repeat("я", MaxMessageRunes+1)},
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
		{name: "multiline", text: "hello\r\n\n  world"},
		{name: "limit", text: strings.Repeat("я", MaxMessageRunes)},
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
