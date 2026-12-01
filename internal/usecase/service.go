package usecase

import "context"

func (u *Usecase) Start(ctx context.Context) error {
	err := make(chan error)
	go u.disc.FindClient(ctx, err)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case e := <-err:
		return e
	}
}
