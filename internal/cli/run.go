// Package cli provides a small example of consuming the UI-facing usecase API.
package cli

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"uuid"

	"github.com/Weit145/local-sender/internal/discovery"
	"github.com/Weit145/local-sender/internal/domain"
	"github.com/Weit145/local-sender/internal/messaging"
	"github.com/Weit145/local-sender/internal/repositories/storage/sqlite"
	"github.com/Weit145/local-sender/internal/transport"
	"github.com/Weit145/local-sender/internal/usecase"
)

type messagingConnector struct {
	*transport.Connector
}

func (c messagingConnector) ClientConnect(ctx context.Context, _ string, conn *transport.Connection) error {
	return c.Connector.ClientConnect(ctx, conn)
}

type connectionTracker struct {
	mx      sync.Mutex
	pending map[uuid.UUID]domain.Device
	active  map[uuid.UUID]domain.Device
}

func newConnectionTracker() *connectionTracker {
	return &connectionTracker{
		pending: make(map[uuid.UUID]domain.Device),
		active:  make(map[uuid.UUID]domain.Device),
	}
}

func (t *connectionTracker) apply(event domain.Event) {
	device := event.Device()
	id := device.Id()
	t.mx.Lock()
	defer t.mx.Unlock()
	switch event.Type() {
	case domain.EventConnectionRequested:
		t.pending[id] = device
	case domain.EventConnectReady:
		delete(t.pending, id)
		t.active[id] = device
	case domain.EventConnectionClosed:
		delete(t.pending, id)
		delete(t.active, id)
	}
}

func (t *connectionTracker) snapshot(pending bool) []domain.Device {
	t.mx.Lock()
	defer t.mx.Unlock()
	source := t.active
	if pending {
		source = t.pending
	}
	result := make([]domain.Device, 0, len(source))
	for _, device := range source {
		result = append(result, device)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Address() < result[j].Address() })
	return result
}

func (t *connectionTracker) find(pending, active bool, match func(domain.Device) bool) (domain.Device, bool) {
	t.mx.Lock()
	defer t.mx.Unlock()
	if active {
		for _, device := range t.active {
			if match(device) {
				return device, true
			}
		}
	}
	if pending {
		for _, device := range t.pending {
			if match(device) {
				return device, true
			}
		}
	}
	return domain.Device{}, false
}

func (t *connectionTracker) resolve(
	ctx context.Context,
	repo *sqlite.Repository,
	key string,
) (domain.Device, error) {
	key = strings.TrimSpace(key)
	if id, err := uuid.Parse(key); err == nil {
		if device, ok := t.find(true, true, func(device domain.Device) bool {
			return device.Id() == id
		}); ok {
			return device, nil
		}
		return repo.GetDeviceByID(ctx, id)
	}

	addr, err := domain.CanonicalAddress(key)
	if err != nil {
		return domain.Device{}, fmt.Errorf("device %q: %w", key, err)
	}
	if device, ok := t.find(true, true, func(device domain.Device) bool {
		return device.Address() == addr
	}); ok {
		return device, nil
	}
	return repo.GetDeviceByAddr(ctx, addr)
}

func defaultDBPath() string {
	if dir, err := os.UserCacheDir(); err == nil && strings.TrimSpace(dir) != "" {
		return filepath.Join(dir, "local-sender", "local-sender.db")
	}
	return "local-sender.db"
}

func printDevices(label string, devices []domain.Device) {
	if len(devices) == 0 {
		fmt.Printf("%s: none\n", label)
		return
	}
	for _, device := range devices {
		fmt.Printf("%s: %s %s\n", label, device.Id(), device.Address())
	}
}

func formatEvent(event domain.Event) string {
	device := event.Device()
	return fmt.Sprintf(
		"event: type=%s device=%s addr=%s text=%q err=%v",
		event.Type(),
		device.Id(),
		device.Address(),
		event.Text(),
		event.Err(),
	)
}

func Run() error {
	tcp := flag.String("tcp", ":8080", "TCP listen address")
	udp := flag.String("udp", ":9999", "UDP discovery listen address")
	broadcast := flag.String("broadcast", "255.255.255.255:9999", "Discovery destination")
	timeout := flag.Duration("timeout", 3*time.Second, "Discovery duration")
	dbPath := flag.String("db", defaultDBPath(), "SQLite database file path")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if dir := filepath.Dir(*dbPath); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create db directory: %w", err)
		}
	}
	repo, err := sqlite.NewRepository(ctx, *dbPath)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer repo.Close()

	uniqueID := uuid.New()
	manager := messaging.NewConnectManager(messagingConnector{transport.NewConnect(*tcp, uniqueID)})
	service := usecase.NewUsecase(
		manager,
		discovery.NewDiscover(*tcp, *udp, *broadcast, uniqueID, *timeout),
		repo,
	)
	if err := service.Start(ctx); err != nil {
		stopCtx, stop := context.WithTimeout(context.Background(), 6*time.Second)
		stopErr := service.Stop(stopCtx)
		stop()
		if stopErr != nil {
			fmt.Fprintf(os.Stderr, "stop: %v\n", stopErr)
		}
		return err
	}
	defer func() {
		stopCtx, stop := context.WithTimeout(context.Background(), 6*time.Second)
		defer stop()
		if err := service.Stop(stopCtx); err != nil {
			fmt.Fprintf(os.Stderr, "stop: %v\n", err)
		}
	}()

	tracker := newConnectionTracker()
	eventsCtx, stopEvents := context.WithCancel(ctx)
	defer stopEvents()
	go func() {
		for {
			select {
			case <-eventsCtx.Done():
				return
			case event, ok := <-service.Events():
				if !ok {
					return
				}
				tracker.apply(event)
				fmt.Println(formatEvent(event))
			}
		}
	}()

	fmt.Println("Commands: interfaces, discover <local-ip>, devices, connections, pending, connect <host:port>, accept <key>, reject <key>, disconnect <key>, send <key> <text>, quit (key: host:port or device UUID)")
	lines := make(chan string)
	scanErrors := make(chan error, 1)
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			select {
			case lines <- scanner.Text():
			case <-eventsCtx.Done():
				return
			}
		}
		scanErrors <- scanner.Err()
		close(lines)
	}()
	for {
		select {
		case <-ctx.Done():
			return nil
		case line, ok := <-lines:
			if !ok {
				return <-scanErrors
			}
			fields := strings.Fields(line)
			if len(fields) == 0 {
				continue
			}
			var err error
			switch {
			case fields[0] == "quit":
				return nil
			case fields[0] == "interfaces":
				var result []domain.InterfaceAddress
				result, err = service.ListInterfaces()
				if err == nil {
					if len(result) == 0 {
						fmt.Println("interfaces: none")
					}
					for _, iface := range result {
						fmt.Printf("interface: name=%s ip=%s network=%s\n", iface.Name, iface.IP(), iface.NetworkString())
					}
				}
			case fields[0] == "devices":
				var devices []domain.Device
				devices, err = repo.GetDevices(ctx)
				if err == nil {
					printDevices("device", devices)
				}
			case fields[0] == "connections":
				printDevices("connection", tracker.snapshot(false))
			case fields[0] == "pending":
				printDevices("pending", tracker.snapshot(true))
			case fields[0] == "discover" && len(fields) == 2:
				var found []domain.Device
				found, err = service.Discover(ctx, fields[1])
				if err == nil {
					printDevices("discovered", found)
				}
			case fields[0] == "connect" && len(fields) == 2:
				var device domain.Device
				device, err = service.Connect(ctx, fields[1])
				if err == nil {
					fmt.Printf("connection: %s %s\n", device.Id(), device.Address())
				}
			case fields[0] == "accept" && len(fields) == 2:
				var device domain.Device
				device, err = tracker.resolve(ctx, repo, fields[1])
				if err == nil {
					err = service.Accept(ctx, device)
				}
			case fields[0] == "reject" && len(fields) == 2:
				var device domain.Device
				device, err = tracker.resolve(ctx, repo, fields[1])
				if err == nil {
					err = service.Reject(ctx, device)
				}
			case fields[0] == "disconnect" && len(fields) == 2:
				var device domain.Device
				device, err = tracker.resolve(ctx, repo, fields[1])
				if err == nil {
					err = service.Disconnect(ctx, device)
				}
			case fields[0] == "send" && len(fields) >= 3:
				var device domain.Device
				device, err = tracker.resolve(ctx, repo, fields[1])
				if err == nil {
					err = service.SendMessage(ctx, device, strings.Join(fields[2:], " "))
				}
			default:
				err = fmt.Errorf("unknown command or missing arguments")
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
	}
}
