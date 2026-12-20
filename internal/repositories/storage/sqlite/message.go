package sqlite

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

func (r *Repository) CreateMessage(
	ctx context.Context,
	msg domain.Message,
) error {
	device := msg.Device()
	_, err := r.ctxGetter.DefaultTrOrDB(ctx, r.db).Exec(
		`INSERT INTO messages (id, device_id, outgoing, msg, create_at)
		VALUES ($1, $2, $3, $4, $5)`,
		msg.Id(),
		device.Id(),
		msg.Outgoing(),
		msg.Text(),
		msg.CreateAt().UTC(),
	)
	if err != nil {
		return fmt.Errorf("insert message %s: %w", msg.Id(), err)
	}
	return nil
}

func (r *Repository) GetMessage(
	ctx context.Context,
	id uuid.UUID,
) (domain.Message, error) {
	var (
		messageID uuid.UUID
		deviceID  uuid.UUID
		outgoing  bool
		text      string
		createAt  time.Time
		address   string
	)
	err := r.ctxGetter.DefaultTrOrDB(ctx, r.db).QueryRow(
		`SELECT m.id, m.device_id, m.outgoing, m.msg, m.create_at, d.address
		FROM messages AS m
		JOIN devices AS d ON d.id = m.device_id
		WHERE m.id = $1`,
		id,
	).Scan(&messageID, &deviceID, &outgoing, &text, &createAt, &address)
	if err != nil {
		var zero domain.Message
		return zero, fmt.Errorf("get message %s: %w", id, err)
	}

	return domain.FromMessage(
		messageID,
		domain.NewDevice(deviceID, address),
		text,
		outgoing,
		createAt,
	), nil
}

func (r *Repository) GetMessages(ctx context.Context, deviceID uuid.UUID) ([]domain.Message, error) {
	rows, err := r.ctxGetter.DefaultTrOrDB(ctx, r.db).Query(
		`SELECT m.id, m.device_id, m.outgoing, m.msg, m.create_at, d.address
		FROM messages AS m
		JOIN devices AS d ON d.id = m.device_id
		WHERE m.device_id = $1
		ORDER BY m.create_at, m.id`,
		deviceID,
	)
	if err != nil {
		return nil, fmt.Errorf("get messages for device %s: %w", deviceID, err)
	}
	defer rows.Close()

	var result []domain.Message
	for rows.Next() {
		var (
			messageID       uuid.UUID
			messageDeviceID uuid.UUID
			outgoing        bool
			text            string
			createAt        time.Time
			address         string
		)
		if err := rows.Scan(&messageID, &messageDeviceID, &outgoing, &text, &createAt, &address); err != nil {
			return nil, fmt.Errorf("scan message for device %s: %w", deviceID, err)
		}
		result = append(result, domain.FromMessage(
			messageID,
			domain.NewDevice(messageDeviceID, address),
			text,
			outgoing,
			createAt,
		))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get messages for device %s: %w", deviceID, err)
	}

	return result, nil
}
