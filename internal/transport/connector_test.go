package transport

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
	"github.com/Weit145/local-sender/internal/messaging/dto"
)

func TestReadTCPBoundaries(t *testing.T) {
	const frame = `{"id":"22222222-2222-4222-8222-222222222222","text":"one\n\ntwo"}`
	for _, tt := range []struct {
		name string
		data string
		want error
	}{
		{"closed", "", io.EOF},
		{"incomplete", frame, io.ErrUnexpectedEOF},
		{"too large", strings.Repeat("x", maxFrameSize) + "\n", bufio.ErrBufferFull},
		{"missing ID", "{\"text\":\"hello\"}\n", domain.ErrInvalidMessage},
		{"blank", strings.Replace(frame, `one\n\ntwo`, `\n`, 1) + "\n", domain.ErrInvalidMessage},
	} {
		t.Run(tt.name, func(t *testing.T) {
			recv := make(chan dto.MessageDTO, 2)
			err := readTCP(t.Context(), strings.NewReader(frame+"\n"+tt.data), recv)
			if !errors.Is(err, tt.want) {
				t.Fatalf("readTCP: got %v, want %v", err, tt.want)
			}
			if len(recv) != 1 || (<-recv).Text != "one\n\ntwo" {
				t.Fatal("expected exactly one complete multiline message")
			}
		})
	}
}

func TestReadTCPAttachment(t *testing.T) {
	t.Parallel()

	id := uuid.MustParse("33333333-3333-4333-8333-333333333333")
	payload := []byte{0, 1, 2, '\n', 255}
	for _, tt := range []struct {
		name string
		data []byte
	}{
		{name: "binary", data: payload},
		{name: "empty", data: []byte{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			raw, err := json.Marshal(dto.MessageDTO{
				ID:         id,
				Attachment: &dto.AttachmentDTO{Name: "файл.bin", Data: tt.data},
			})
			if err != nil {
				t.Fatal(err)
			}
			recv := make(chan dto.MessageDTO, 1)
			if err := readTCP(t.Context(), bytes.NewReader(append(raw, '\n')), recv); !errors.Is(err, io.EOF) {
				t.Fatalf("readTCP: got %v, want EOF", err)
			}
			msg := <-recv
			if msg.ID != id || msg.Text != "" || msg.Attachment == nil {
				t.Fatalf("decoded message = %+v", msg)
			}
			if msg.Attachment.Name != "файл.bin" || !bytes.Equal(msg.Attachment.Data, tt.data) {
				t.Fatalf("decoded attachment = %+v", msg.Attachment)
			}
		})
	}

	t.Run("empty data field from JSON null", func(t *testing.T) {
		t.Parallel()
		data := []byte(`{"id":"33333333-3333-4333-8333-333333333333","attachment":{"name":"empty.bin","data":null}}` + "\n")
		recv := make(chan dto.MessageDTO, 1)
		if err := readTCP(t.Context(), bytes.NewReader(data), recv); !errors.Is(err, io.EOF) {
			t.Fatalf("readTCP: got %v, want EOF", err)
		}
		if msg := <-recv; msg.Attachment == nil || len(msg.Attachment.Data) != 0 {
			t.Fatalf("decoded message = %+v", msg)
		}
	})

	invalid := []struct {
		name string
		msg  dto.MessageDTO
		want error
	}{
		{
			name: "both text and attachment",
			msg:  dto.MessageDTO{ID: id, Text: "hi", Attachment: &dto.AttachmentDTO{Name: "a.txt"}},
			want: domain.ErrInvalidMessage,
		},
		{
			name: "unsafe name",
			msg:  dto.MessageDTO{ID: id, Attachment: &dto.AttachmentDTO{Name: "../a.txt"}},
			want: domain.ErrInvalidAttachment,
		},
		{
			name: "too large",
			msg: dto.MessageDTO{ID: id, Attachment: &dto.AttachmentDTO{
				Name: "big.bin",
				Data: make([]byte, domain.MaxAttachmentSize+1),
			}},
			want: domain.ErrAttachmentTooLarge,
		},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := tt.msg.Validate(); !errors.Is(err, tt.want) {
				t.Fatalf("Validate() = %v, want %v", err, tt.want)
			}
		})
	}
}
