package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
	"github.com/Weit145/local-sender/internal/repositories/storage/sqlite/model"
	"github.com/jmoiron/sqlx"
)

const selectMessages = `SELECT m.id, m.device_id, m.outgoing, m.msg, m.create_at, d.address
	FROM messages AS m
	JOIN devices AS d ON d.id = m.device_id`

type messageWithDevice struct {
	model.Message
	Address string `db:"address"`
}

func (r *Repository) CreateMessage(ctx context.Context, msg domain.Message) error {
	device := msg.Device()
	_, err := r.ctxGetter.DefaultTrOrDB(ctx, r.db).ExecContext(
		ctx,
		`INSERT INTO messages (id, device_id, outgoing, msg, create_at)
		VALUES ($1, $2, $3, $4, $5)`,
		msg.Id().String(),
		device.Id().String(),
		msg.Outgoing(),
		msg.Text(),
		msg.CreateAt().UTC(),
	)
	if err != nil {
		return fmt.Errorf("insert message %s: %w", msg.Id(), err)
	}
	return nil
}

func (r *Repository) GetMessage(ctx context.Context, id uuid.UUID) (domain.Message, error) {
	var row messageWithDevice
	err := sqlx.GetContext(ctx, r.messageReader(ctx), &row, selectMessages+`
		WHERE m.id = $1`, id.String())
	if err != nil {
		return domain.Message{}, fmt.Errorf("get message %s: %w", id, err)
	}

	msg, err := row.toDomain()
	if err != nil {
		return domain.Message{}, fmt.Errorf("decode message %s: %w", id, err)
	}
	return msg, nil
}

func (r *Repository) GetMessages(ctx context.Context, deviceID uuid.UUID) ([]domain.Message, error) {
	rows := []messageWithDevice{}
	err := sqlx.SelectContext(ctx, r.messageReader(ctx), &rows, selectMessages+`
		WHERE m.device_id = $1
		ORDER BY m.create_at, m.id`, deviceID.String())
	if err != nil {
		return nil, fmt.Errorf("get messages for device %s: %w", deviceID, err)
	}

	messages := make([]domain.Message, 0, len(rows))
	for _, row := range rows {
		msg, err := row.toDomain()
		if err != nil {
			return nil, fmt.Errorf("decode message %s for device %s: %w", row.Id, deviceID, err)
		}
		messages = append(messages, msg)
	}
	return messages, nil
}

func (r *Repository) messageReader(ctx context.Context) sqlx.ExtContext {
	db := sqlx.NewDb(r.db, "sqlite")
	if tx, ok := r.ctxGetter.DefaultTrOrDB(ctx, r.db).(*sql.Tx); ok {
		return &sqlx.Tx{Tx: tx, Mapper: db.Mapper}
	}
	return db
}

func (row messageWithDevice) toDomain() (domain.Message, error) {
	device, err := (model.Device{Id: row.DeviceId, Address: row.Address}).ToDomain()
	if err != nil {
		return domain.Message{}, err
	}
	return row.Message.ToDomain(device)
}
