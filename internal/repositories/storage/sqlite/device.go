package sqlite

import (
	"context"
	"fmt"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

type DeviceRepo interface {
}

func (r *Repository) CreateNewDevice(
	ctx context.Context,
	device domain.Device,
) error {
	_, err := r.ctxGetter.DefaultTrOrDB(ctx, r.db).Exec(
		`INSERT INTO devices (id, address)
		VALUES ($1, $2)`,
		device.Id(), device.Address(),
	)
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

func (r *Repository) GetDeviceByID(
	ctx context.Context,
	id uuid.UUID,
) (domain.Device, error) {
	var (
		deviceID uuid.UUID
		address  string
	)
	err := r.ctxGetter.DefaultTrOrDB(ctx, r.db).QueryRow(
		`SELECT id, address
		FROM devices
		WHERE id = $1`,
		id,
	).Scan(&deviceID, &address)
	if err != nil {
		var zero domain.Device
		return zero, fmt.Errorf("get device by ID %s: %w", id, err)
	}

	return domain.NewDevice(deviceID, address), nil
}

func (r *Repository) GetDeviceByAddr(
	ctx context.Context,
	addr string,
) (domain.Device, error) {
	var (
		deviceID uuid.UUID
		address  string
	)
	err := r.ctxGetter.DefaultTrOrDB(ctx, r.db).QueryRow(
		`SELECT id, address
		FROM devices
		WHERE address = $1`,
		addr,
	).Scan(&deviceID, &address)
	if err != nil {
		var zero domain.Device
		return zero, fmt.Errorf("get device by Address %s: %w", addr, err)
	}

	return domain.NewDevice(deviceID, address), nil
}

func (r *Repository) GetDevices(ctx context.Context) ([]domain.Device, error) {
	var (
		deviceID uuid.UUID
		address  string
	)
	rows, err := r.ctxGetter.DefaultTrOrDB(ctx, r.db).Query(
		`SELECT id, address
		FROM devices`,
	)
	if err != nil {
		return nil, fmt.Errorf("get devices: %w", err)
	}
	defer rows.Close()

	var result []domain.Device
	for rows.Next() {
		if err := rows.Scan(&deviceID, &address); err != nil {
			return nil, err
		}
		result = append(result, domain.NewDevice(deviceID, address))
	}

	return result, nil
}
