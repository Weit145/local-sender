package model

import (
	"time"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

type Message struct {
	Id       uuid.UUID `db:"id"`
	DeviceId uuid.UUID `db:"device_id"`
	Outgoing bool      `db:"outgoing"`
	Msg      string    `db:"msg"`
	CreateAt time.Time `db:"create_at"`
}

func (m Message) ToDomain(device domain.Device) (domain.Message, error) {
	return domain.FromMessage(
		m.Id,
		device,
		m.Msg,
		m.Outgoing,
		m.CreateAt,
	), nil
}
