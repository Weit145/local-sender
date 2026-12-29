package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	MaxAttachmentSize      = 10 << 20
	MaxAttachmentNameRunes = 255
)

type Attachment struct {
	name string
	data []byte
}

// NewAttachment takes ownership of data; callers must not modify the slice after passing it.
func NewAttachment(name string, data []byte) (Attachment, error) {
	if err := ValidateAttachmentName(name); err != nil {
		return Attachment{}, err
	}
	if len(data) > MaxAttachmentSize {
		return Attachment{}, ErrAttachmentTooLarge
	}
	return Attachment{name: name, data: data}, nil
}

func (a Attachment) Name() string { return a.name }
func (a Attachment) Size() int    { return len(a.data) }
func (a Attachment) Data() []byte { return a.data }

func ValidateAttachmentName(name string) error {
	if name == "" || !utf8.ValidString(name) {
		return ErrInvalidAttachment
	}
	if utf8.RuneCountInString(name) > MaxAttachmentNameRunes {
		return ErrInvalidAttachment
	}
	if strings.TrimSpace(name) == "" || name == "." || name == ".." {
		return ErrInvalidAttachment
	}
	for _, r := range name {
		if r == '/' || r == '\\' || unicode.IsControl(r) {
			return ErrInvalidAttachment
		}
	}
	return nil
}
