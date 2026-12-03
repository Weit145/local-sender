package usecase

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"
	"uuid"

	"github.com/Weit145/local-sender/internal/domain"
)

func (u *Usecase) Connect(ctx context.Context, address string) (ConnectionInfo, error) {
	addr, err := canonicalAddress(address)
	if err != nil {
		return ConnectionInfo{}, err
	}
	opCtx, finish, err := u.begin(ctx)
	if err != nil {
		return ConnectionInfo{}, err
	}
	defer finish()
	u.mu.Lock()
	if u.stopping || opCtx.Err() != nil {
		u.mu.Unlock()
		if opCtx.Err() != nil {
			return ConnectionInfo{}, opCtx.Err()
		}
		return ConnectionInfo{}, ErrNotRunning
	}
	for _, s := range u.sessions {
		if s.info.Address == addr && s.info.Status != StatusDisconnected {
			info := s.info
			u.mu.Unlock()
			return info, nil
		}
	}
	connectionCtx, cancel := context.WithCancel(u.ctx)
	// Events may arrive before Connect returns; the reducer uses the same mutex.
	id := u.con.Connect(connectionCtx, addr)
	if id == uuid.Nil() {
		cancel()
		u.mu.Unlock()
		return ConnectionInfo{}, ErrNotRunning
	}
	if existing, ok := u.sessions[id]; ok {
		cancel()
		info := existing.info
		u.mu.Unlock()
		return info, ErrInvalidConnectionState
	}
	s := &session{info: ConnectionInfo{ID: id.String(), Address: addr, Status: StatusConnecting}, cancel: cancel, ready: make(chan struct{})}
	u.sessions[id] = s
	u.wg.Add(1)
	go u.waitConnection(connectionCtx, id, s.ready)
	info := s.info
	u.mu.Unlock()
	u.publish(Event{Type: EventStateChanged})
	return info, nil
}

func (u *Usecase) waitConnection(ctx context.Context, id uuid.UUID, ready <-chan struct{}) {
	defer u.wg.Done()
	timer := time.NewTimer(u.connectTimeout)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-ready:
	case <-timer.C:
		u.mu.Lock()
		s := u.sessions[id]
		if u.stopping || s.info.Status != StatusConnecting {
			u.mu.Unlock()
			return
		}
		s.info.Status = StatusDisconnected
		s.cancel()
		info := s.info
		u.mu.Unlock()
		u.publish(Event{Type: EventConnectionClosed, Connection: info, Error: context.DeadlineExceeded.Error()})
	}
}

func (u *Usecase) CancelConnect(addr string) error {
	address, err := canonicalAddress(addr)
	if err != nil {
		return err
	}
	_, finish, err := u.begin(context.Background())
	if err != nil {
		return err
	}
	defer finish()
	u.mu.Lock()
	for _, s := range u.sessions {
		if s.info.Address == address && !s.info.Incoming && s.info.Status == StatusConnecting {
			s.info.Status = StatusDisconnected
			s.cancel()
			info := s.info
			u.mu.Unlock()
			u.publish(Event{Type: EventConnectionClosed, Connection: info})
			return nil
		}
	}
	u.mu.Unlock()
	return ErrInvalidConnectionState
}

func (u *Usecase) AcceptConnection(id string) error { return u.decide(id, true) }
func (u *Usecase) RejectConnection(id string) error { return u.decide(id, false) }

func (u *Usecase) decide(rawID string, accept bool) error {
	ctx, finish, err := u.begin(context.Background())
	if err != nil {
		return err
	}
	defer finish()
	id, err := uuid.Parse(rawID)
	if err != nil {
		return ErrInvalidConnectionState
	}
	u.mu.Lock()
	s, ok := u.sessions[id]
	if !ok || !s.info.Incoming || s.decided || s.info.Status != StatusAwaitingApproval {
		u.mu.Unlock()
		return ErrInvalidConnectionState
	}
	s.decided = true
	u.mu.Unlock()
	if accept {
		err = u.con.Accept(ctx, id)
	} else {
		err = u.con.Reject(ctx, id)
	}
	u.mu.Lock()
	if err != nil {
		s.decided = false
	}
	u.mu.Unlock()
	if err == nil {
		u.publish(Event{Type: EventStateChanged})
	}
	return err
}

func (u *Usecase) Disconnect(rawID string) error {
	ctx, finish, err := u.begin(context.Background())
	if err != nil {
		return err
	}
	defer finish()
	id, err := uuid.Parse(rawID)
	if err != nil {
		return ErrInvalidConnectionState
	}
	u.mu.Lock()
	s, ok := u.sessions[id]
	if !ok || s.info.Status == StatusDisconnected {
		u.mu.Unlock()
		return ErrInvalidConnectionState
	}
	info := s.info
	u.mu.Unlock()
	if !info.Incoming && info.Status == StatusConnecting {
		return u.CancelConnect(info.Address)
	}
	err = u.con.Disconnect(ctx, id)
	if errors.Is(err, domain.ErrConnectDone) {
		return nil
	}
	return err
}

func (u *Usecase) SendMessage(ctx context.Context, rawID, text string) error {
	if strings.TrimSpace(text) == "" || strings.ContainsAny(text, "\r\n") {
		return ErrInvalidMessage
	}
	ctx, finish, err := u.begin(ctx)
	if err != nil {
		return err
	}
	defer finish()
	id, err := uuid.Parse(rawID)
	if err != nil {
		return ErrInvalidConnectionState
	}
	u.mu.Lock()
	s, ok := u.sessions[id]
	connected := ok && s.info.Status == StatusConnected
	u.mu.Unlock()
	if !connected {
		return ErrInvalidConnectionState
	}
	return u.con.SendMessage(ctx, id, text)
}

func (u *Usecase) ListConnections() []ConnectionInfo {
	u.mu.Lock()
	defer u.mu.Unlock()
	result := make([]ConnectionInfo, 0, len(u.sessions))
	for _, s := range u.sessions {
		result = append(result, s.info)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (u *Usecase) ListPendingRequests() []ConnectionRequest {
	u.mu.Lock()
	defer u.mu.Unlock()
	result := make([]ConnectionRequest, 0)
	for _, s := range u.sessions {
		if s.info.Incoming && !s.decided && s.info.Status == StatusAwaitingApproval {
			result = append(result, ConnectionRequest{ID: s.info.ID, Address: s.info.Address})
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}
