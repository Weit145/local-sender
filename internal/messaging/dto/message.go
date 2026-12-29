package dto

import (
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

type MessageDTO struct {
	ID   uuid.UUID `json:"id"`
	Text string    `json:"text"`
}

func DomainToDTO(domain domain.Message) MessageDTO {
	return MessageDTO{
		ID:   domain.Id(),
		Text: domain.Text(),
	}
}
