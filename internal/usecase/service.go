package usecase

import (
	"context"
	"errors"
	"time"
)

func (u *Usecase) Start(parent context.Context) (err error) {
	if err := parent.Err(); err != nil {
		return err
	}
	u.mu.Lock()
	if u.stopping {
		u.mu.Unlock()
		return ErrNotRunning
	}
	if u.started {
		u.mu.Unlock()
		return ErrAlreadyStarted
	}
	u.started = true
	u.ctx, u.cancel = context.WithCancel(parent)
	u.wg.Add(1)
	go u.readEvents()
	u.mu.Unlock()
	defer func() {
		close(u.startDone)
		if err != nil {
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			if stopErr := u.Stop(cleanupCtx); stopErr != nil {
				err = errors.Join(err, stopErr)
			}
		}
	}()
	if err = u.con.StartServer(u.ctx); err != nil {
		return err
	}
	ready := make(chan error, 1)
	udpResult := make(chan error, 1)
	u.wg.Add(1)
	go func() {
		defer u.wg.Done()
		udpResult <- u.disc.FindClient(u.ctx, ready)
	}()
	select {
	case <-u.ctx.Done():
		return u.ctx.Err()
	case err = <-ready:
		if err != nil {
			return err
		}
	}
	u.mu.Lock()
	if u.stopping || u.ctx.Err() != nil {
		u.mu.Unlock()
		return context.Canceled
	}
	u.running = true
	u.wg.Add(1)
	u.mu.Unlock()
	go func() {
		defer u.wg.Done()
		select {
		case <-u.ctx.Done():
			u.beginStop()
		case <-u.serverDone:
			u.fail(errors.New("TCP server stopped unexpectedly"))
		case err := <-udpResult:
			if err == nil {
				err = errors.New("discovery server stopped unexpectedly")
			}
			u.fail(err)
		}
	}()
	return nil
}

func (u *Usecase) fail(err error) {
	u.mu.Lock()
	if u.stopping {
		u.mu.Unlock()
		return
	}
	if u.ctx.Err() != nil {
		u.mu.Unlock()
		u.beginStop()
		return
	}
	u.lastError = err.Error()
	// Retain the error in the snapshot even if a slow subscriber fills the queue.
	select {
	case u.out <- Event{Type: EventError, Error: err.Error()}:
	default:
	}
	u.mu.Unlock()
	u.beginStop()
}

func (u *Usecase) beginStop() {
	u.mu.Lock()
	if u.stopping {
		u.mu.Unlock()
		return
	}
	u.stopping = true
	u.running = false
	close(u.publishDone)
	if !u.started {
		close(u.startDone)
	}
	if u.cancel != nil {
		u.cancel()
	}
	for _, s := range u.sessions {
		s.info.Status = StatusDisconnected
		if s.cancel != nil {
			s.cancel()
		}
	}
	u.mu.Unlock()
	go func() {
		<-u.startDone
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := u.con.Stop(ctx)
		u.wg.Wait()
		u.mu.Lock()
		u.stopErr = err
		close(u.out)
		close(u.stopDone)
		u.mu.Unlock()
	}()
}

func (u *Usecase) Stop(ctx context.Context) error {
	u.beginStop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-u.stopDone:
		u.mu.Lock()
		defer u.mu.Unlock()
		return u.stopErr
	}
}
