package domain

import (
	"strings"
	"time"
	"unicode/utf8"
	"uuid"
)

type Message struct {
	id         uuid.UUID
	device     Device
	outgoing   bool
	msg        string
	attachment *Attachment
	createAt   time.Time
}

func (m Message) Id() uuid.UUID       { return m.id }
func (m Message) Device() Device      { return m.device }
func (m Message) Outgoing() bool      { return m.outgoing }
func (m Message) CreateAt() time.Time { return m.createAt }

func (m Message) Text() string {
	if m.attachment != nil {
		return m.attachment.name
	}
	return m.msg
}

func (m Message) Attachment() (Attachment, bool) {
	if m.attachment == nil {
		return Attachment{}, false
	}
	return *m.attachment, true
}

func NewMessage(device Device, msg string, outgoing bool) Message {
	return Message{
		id:       uuid.New(),
		device:   device,
		outgoing: outgoing,
		msg:      msg,
		createAt: time.Now(),
	}
}

func NewAttachmentMessage(device Device, attachment Attachment, outgoing bool) Message {
	return Message{
		id:         uuid.New(),
		device:     device,
		outgoing:   outgoing,
		attachment: &attachment,
		createAt:   time.Now(),
	}
}

func FromMessage(
	id uuid.UUID,
	device Device,
	msg string,
	outgoing bool,
	createAt time.Time,
) Message {
	return Message{
		id:       id,
		device:   device,
		msg:      msg,
		outgoing: outgoing,
		createAt: createAt,
	}
}

func FromAttachmentMessage(
	id uuid.UUID,
	device Device,
	attachment Attachment,
	outgoing bool,
	createAt time.Time,
) Message {
	return Message{
		id:         id,
		device:     device,
		outgoing:   outgoing,
		attachment: &attachment,
		createAt:   createAt,
	}
}

const MaxMessageRunes = 16000

func ValidateMessage(text string) error {
	if strings.TrimSpace(text) == "" || utf8.RuneCountInString(text) > MaxMessageRunes {
		return ErrInvalidMessage
	}
	return nil
}
