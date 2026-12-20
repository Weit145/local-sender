package model

import (
	"fmt"
	"time"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

type Message struct {
	Id       string    `db:"id"`
	DeviceId string    `db:"device_id"`
	Outgoing bool      `db:"outgoing"`
	Msg      string    `db:"msg"`
	CreateAt time.Time `db:"create_at"`
}

func (m Message) ToDomain(device domain.Device) (domain.Message, error) {
	id, err := uuid.Parse(m.Id)
	if err != nil {
		return domain.Message{}, fmt.Errorf("parse message ID: %w", err)
	}
	return domain.FromMessage(
		id,
		device,
		m.Msg,
		m.Outgoing,
		m.CreateAt,
	), nil
}
