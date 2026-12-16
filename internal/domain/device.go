package domain

import "uuid"

type Device struct {
	id      uuid.UUID
	address string
}

func (d *Device) Id() uuid.UUID   { return d.id }
func (d *Device) Address() string { return d.address }

func NewDevice(id uuid.UUID, address string) Device {
	return Device{
		id:      id,
		address: address,
	}
}
