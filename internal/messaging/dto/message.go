package dto

import (
	"time"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

type AttachmentDTO struct {
	Name string `json:"name"`
	Data []byte `json:"data"`
}

type MessageDTO struct {
	ID         uuid.UUID      `json:"id"`
	Text       string         `json:"text,omitempty"`
	Attachment *AttachmentDTO `json:"attachment,omitempty"`
}

func DomainToDTO(domain domain.Message) MessageDTO {
	result := MessageDTO{ID: domain.Id()}
	if attachment, ok := domain.Attachment(); ok {
		result.Attachment = &AttachmentDTO{
			Name: attachment.Name(),
			Data: attachment.Data(),
		}
		return result
	}
	result.Text = domain.Text()
	return result
}

func DomainFromDTO(
	msg MessageDTO,
	device domain.Device,
	outgoing bool,
	createAt time.Time,
) (domain.Message, error) {
	if err := msg.Validate(); err != nil {
		return domain.Message{}, err
	}
	if msg.Attachment != nil {
		attachment, err := domain.NewAttachment(msg.Attachment.Name, msg.Attachment.Data)
		if err != nil {
			return domain.Message{}, err
		}
		return domain.FromAttachmentMessage(msg.ID, device, attachment, outgoing, createAt), nil
	}
	return domain.FromMessage(msg.ID, device, msg.Text, outgoing, createAt), nil
}

func (m MessageDTO) Validate() error {
	if m.ID == uuid.Nil() {
		return domain.ErrInvalidMessage
	}
	if m.Attachment != nil {
		if m.Text != "" {
			return domain.ErrInvalidMessage
		}
		if _, err := domain.NewAttachment(m.Attachment.Name, m.Attachment.Data); err != nil {
			return err
		}
		return nil
	}
	return domain.ValidateMessage(m.Text)
}
