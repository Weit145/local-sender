package usecase

import (
	"context"
	"sync"
	"time"
	"uuid"

	"github.com/Weit145/local-sender/internal/usecase/port"
)

type session struct {
	info    ConnectionInfo
	cancel  context.CancelFunc
	ready   chan struct{}
	decided bool
}

type Usecase struct {
	mu             sync.Mutex
	con            port.Messager
	disc           port.Discover
	serverDone     <-chan struct{}
	ctx            context.Context
	cancel         context.CancelFunc
	started        bool
	running        bool
	stopping       bool
	lastError      string
	startDone      chan struct{}
	stopDone       chan struct{}
	publishDone    chan struct{}
	stopErr        error
	wg             sync.WaitGroup
	out            chan Event
	sessions       map[uuid.UUID]*session
	devices        []Device
	searching      bool
	connectTimeout time.Duration
}

func NewUsecase(con port.Messager, disc port.Discover, serverDone <-chan struct{}) *Usecase {
	return &Usecase{
		con: con, disc: disc, serverDone: serverDone,
		startDone: make(chan struct{}), stopDone: make(chan struct{}),
		publishDone: make(chan struct{}), out: make(chan Event, 128),
		sessions: make(map[uuid.UUID]*session), devices: make([]Device, 0),
		connectTimeout: 60 * time.Second,
	}
}

func (u *Usecase) Events() <-chan Event { return u.out }

func (u *Usecase) Running() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.running
}

func (u *Usecase) LastError() string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.lastError
}

func (u *Usecase) publish(event Event) {
	select {
	case <-u.publishDone:
		return
	default:
	}
	select {
	case u.out <- event:
	case <-u.publishDone:
	}
}

// Every operation that can publish is counted before shutdown can wait for it.
func (u *Usecase) begin(ctx context.Context) (context.Context, func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	if !u.running || u.stopping {
		return nil, nil, ErrNotRunning
	}
	u.wg.Add(1)
	opCtx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(u.ctx, cancel)
	return opCtx, func() { stop(); cancel(); u.wg.Done() }, nil
}
