package model

import (
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

type Device struct {
	Id      uuid.UUID `db:"id"`
	Address string    `db:"address"`
}

func (d Device) ToDomain() (domain.Device, error) {
	return domain.NewDevice(d.Id, d.Address), nil
}
