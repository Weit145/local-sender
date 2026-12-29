package usecase

import (
	"context"
	"database/sql"
	"errors"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

func (u *Usecase) Connect(ctx context.Context, address string) (domain.Device, error) {
	addr, err := domain.CanonicalAddress(address)
	if err != nil {
		return domain.Device{}, err
	}

	device, err := u.repo.GetDeviceByAddr(ctx, addr)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return domain.Device{}, err
	}
	if errors.Is(err, sql.ErrNoRows) {
		device = domain.NewDevice(uuid.New(), addr)
		if err := u.repo.CreateNewDevice(ctx, device); err != nil {
			return domain.Device{}, err
		}
	}

	if err := u.con.Connect(ctx, device); err != nil {
		return domain.Device{}, err
	}
	return device, nil
}

func (u *Usecase) SendMessage(ctx context.Context, device domain.Device, text string) error {
	if err := domain.ValidateMessage(text); err != nil {
		return err
	}
	msg := domain.NewMessage(device, text, true)
	if err := u.con.SendMessage(ctx, device, msg); err != nil {
		return err
	}
	return u.repo.CreateMessage(ctx, msg)
}

func (u *Usecase) SendFile(ctx context.Context, device domain.Device, name string, data []byte) error {
	attachment, err := domain.NewAttachment(name, data)
	if err != nil {
		return err
	}
	msg := domain.NewAttachmentMessage(device, attachment, true)
	if err := u.con.SendMessage(ctx, device, msg); err != nil {
		return err
	}
	return u.repo.CreateMessage(ctx, msg)
}

func (u *Usecase) ensureDevice(ctx context.Context, device domain.Device) error {
	if _, err := u.repo.GetDeviceByID(ctx, device.Id()); err == nil {
		return nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	return u.repo.CreateNewDevice(ctx, device)
}

func (u *Usecase) Accept(ctx context.Context, device domain.Device) error {
	return u.con.Accept(ctx, device)
}

func (u *Usecase) Reject(ctx context.Context, device domain.Device) error {
	return u.con.Reject(ctx, device)
}

func (u *Usecase) Disconnect(ctx context.Context, device domain.Device) error {
	return u.con.Disconnect(ctx, device)
}
