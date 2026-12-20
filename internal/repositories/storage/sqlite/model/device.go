package model

import (
	"fmt"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

type Device struct {
	Id      string `db:"id"`
	Address string `db:"address"`
}

func (d Device) ToDomain() (domain.Device, error) {
	id, err := uuid.Parse(d.Id)
	if err != nil {
		return domain.Device{}, fmt.Errorf("parse device ID: %w", err)
	}
	return domain.NewDevice(id, d.Address), nil
}
