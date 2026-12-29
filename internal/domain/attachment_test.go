package domain

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"uuid"
)

func TestValidateAttachmentName(t *testing.T) {
	t.Parallel()

	invalid := []struct {
		name string
		file string
	}{
		{name: "empty", file: ""},
		{name: "spaces", file: "   "},
		{name: "dot", file: "."},
		{name: "dotdot", file: ".."},
		{name: "slash", file: "dir/file.txt"},
		{name: "backslash", file: `dir\file.txt`},
		{name: "nul", file: "bad\x00name"},
		{name: "newline", file: "bad\nname"},
		{name: "invalid utf8", file: string([]byte{0xff, 0xfe})},
		{name: "too long", file: strings.Repeat("я", MaxAttachmentNameRunes+1)},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateAttachmentName(tt.file); !errors.Is(err, ErrInvalidAttachment) {
				t.Fatalf("ValidateAttachmentName(%q) = %v, want %v", tt.file, err, ErrInvalidAttachment)
			}
		})
	}

	for _, name := range []string{"report.txt", "фото 1.png", ".hidden", strings.Repeat("a", MaxAttachmentNameRunes)} {
		t.Run("valid "+name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateAttachmentName(name); err != nil {
				t.Fatalf("ValidateAttachmentName(%q): %v", name, err)
			}
		})
	}
}

func TestNewAttachmentLimits(t *testing.T) {
	t.Parallel()

	empty, err := NewAttachment("empty.bin", nil)
	if err != nil {
		t.Fatalf("NewAttachment empty: %v", err)
	}
	if empty.Size() != 0 || len(empty.Data()) != 0 {
		t.Fatalf("empty attachment size = %d, data = %d", empty.Size(), len(empty.Data()))
	}

	data := bytes.Repeat([]byte{0, 1, 2, 255}, MaxAttachmentSize/4)
	limit, err := NewAttachment("limit.bin", data)
	if err != nil {
		t.Fatalf("NewAttachment at limit: %v", err)
	}
	if limit.Size() != MaxAttachmentSize || !bytes.Equal(limit.Data(), data) {
		t.Fatal("attachment at limit changed data")
	}

	if _, err := NewAttachment("big.bin", make([]byte, MaxAttachmentSize+1)); !errors.Is(err, ErrAttachmentTooLarge) {
		t.Fatalf("NewAttachment over limit = %v, want %v", err, ErrAttachmentTooLarge)
	}
	if _, err := NewAttachment("../evil", nil); !errors.Is(err, ErrInvalidAttachment) {
		t.Fatalf("NewAttachment bad name = %v, want %v", err, ErrInvalidAttachment)
	}
}

func TestAttachmentMessageUsesNameAsText(t *testing.T) {
	t.Parallel()

	device := NewDevice(uuid.New(), "127.0.0.1:8080")
	attachment, err := NewAttachment("photo.png", []byte{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	message := NewAttachmentMessage(device, attachment, true)
	if message.Text() != "photo.png" {
		t.Fatalf("Text() = %q, want file name", message.Text())
	}
	got, ok := message.Attachment()
	if !ok || got.Name() != "photo.png" || !bytes.Equal(got.Data(), []byte{1, 2, 3}) {
		t.Fatalf("Attachment() = %+v, %v", got, ok)
	}
	textMessage := NewMessage(device, "hello", false)
	if _, ok := textMessage.Attachment(); ok {
		t.Fatal("text message reported an attachment")
	}
}
