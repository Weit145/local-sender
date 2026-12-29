package transport

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"testing"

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
