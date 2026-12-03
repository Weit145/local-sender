package usecase

import (
	"errors"
	"github.com/Weit145/local-sender/internal/domain"
)

func (u *Usecase) readEvents() {
	defer u.wg.Done()
	for {
		select {
		case <-u.ctx.Done():
			return
		case event, ok := <-u.con.Events():
			if !ok {
				u.fail(errors.New("messaging event stream closed unexpectedly"))
				return
			}
			u.applyEvent(event)
		}
	}
}

func (u *Usecase) applyEvent(event domain.Event) {
	if event.Type() == domain.EventServerError {
		if err := event.Err(); err != nil {
			u.fail(err)
		}
		return
	}
	u.mu.Lock()
	if u.stopping {
		u.mu.Unlock()
		return
	}
	id := event.Id()
	s, ok := u.sessions[id]
	if event.Type() == domain.EventConnectionRequested && !ok {
		s = &session{info: ConnectionInfo{ID: id.String(), Address: event.Address(), Incoming: true, Status: StatusAwaitingApproval}, ready: make(chan struct{})}
		u.sessions[id] = s
		ok = true
	}
	if !ok || s.info.Status == StatusDisconnected {
		u.mu.Unlock()
		return
	}
	result := Event{Type: EventConnectionChanged}
	switch event.Type() {
	case domain.EventConnectionRequested:
	case domain.EventConnectReady:
		if s.info.Status == StatusConnected {
			u.mu.Unlock()
			return
		}
		s.info.Status = StatusConnected
		s.decided = true
		close(s.ready)
		result.Type = EventConnectionReady
	case domain.EventConnectionClosed:
		s.info.Status = StatusDisconnected
		if s.cancel != nil {
			s.cancel()
		}
		result.Type = EventConnectionClosed
		if err := event.Err(); err != nil && !(s.info.Incoming && errors.Is(err, domain.ErrRejected)) {
			result.Error = err.Error()
		}
	case domain.EventMessageReceived:
		result.Type = EventMessageReceived
		result.Message = event.Text()
	default:
		u.mu.Unlock()
		return
	}
	result.Connection = s.info
	u.mu.Unlock()
	u.publish(result)
}
