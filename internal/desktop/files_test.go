package desktop

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Weit145/local-sender/internal/domain"
)

type fakeFileDialogs struct {
	mu        sync.Mutex
	openFunc  func(title string) (string, error)
	saveFunc  func(title, defaultName string) (string, error)
	openCalls int
	saveCalls int
}

func (f *fakeFileDialogs) OpenFile(title string) (string, error) {
	f.mu.Lock()
	f.openCalls++
	fn := f.openFunc
	f.mu.Unlock()
	if fn == nil {
		return "", nil
	}
	return fn(title)
}

func (f *fakeFileDialogs) SaveFile(title, defaultName string) (string, error) {
	f.mu.Lock()
	f.saveCalls++
	fn := f.saveFunc
	f.mu.Unlock()
	if fn == nil {
		return "", nil
	}
	return fn(title, defaultName)
}

func pathDialogs(openPath, savePath string) *fakeFileDialogs {
	return &fakeFileDialogs{
		openFunc: func(string) (string, error) { return openPath, nil },
		saveFunc: func(string, string) (string, error) { return savePath, nil },
	}
}

func setDialogs(app *App, dialogs fileDialogs) {
	app.mu.Lock()
	app.dialogs = dialogs
	app.mu.Unlock()
}

func setOpener(app *App, opener func(string) error) {
	app.mu.Lock()
	app.openFile = opener
	app.mu.Unlock()
}

func messageByID(t *testing.T, app *App, id uint64) Message {
	t.Helper()
	for _, message := range app.Snapshot().Messages {
		if message.ID == id {
			return message
		}
	}
	t.Fatalf("message %d not found", id)
	return Message{}
}

func newConnectedApps(t *testing.T) (*App, *App, string, string) {
	t.Helper()
	settingsA := Settings{
		TCPAddress:    availableAddress(t, "tcp"),
		UDPAddress:    availableAddress(t, "udp"),
		SearchTimeout: 1,
	}
	settingsB := Settings{
		TCPAddress:    availableAddress(t, "tcp"),
		UDPAddress:    availableAddress(t, "udp"),
		SearchTimeout: 1,
	}
	settingsA.BroadcastAddress = settingsB.UDPAddress
	settingsB.BroadcastAddress = settingsA.UDPAddress
	appA := newTestAppWithSettings(t, settingsA)
	appB := newTestAppWithSettings(t, settingsB)
	connection, err := appA.Connect(settingsB.TCPAddress)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	var request ConnectionRequest
	waitFor(t, 2*time.Second, "incoming request", func() bool {
		requests := appB.Snapshot().Requests
		if len(requests) == 1 {
			request = requests[0]
			return true
		}
		return false
	})
	if err := appB.Accept(request.ID); err != nil {
		t.Fatalf("Accept: %v", err)
	}
	waitFor(t, 2*time.Second, "connections to be ready", func() bool {
		return connectionStatus(appA.Snapshot().Connections, connection.ID) == statusConnected &&
			connectionStatus(appB.Snapshot().Connections, request.ID) == statusConnected
	})
	return appA, appB, connection.ID, request.ID
}

func waitForFile(t *testing.T, app *App, connectionID, name string, size int64) Message {
	t.Helper()
	var found Message
	waitFor(t, 15*time.Second, "file message "+name, func() bool {
		for _, message := range app.Snapshot().Messages {
			if message.ConnectionID == connectionID && message.FileName == name {
				found = message
				return true
			}
		}
		return false
	})
	if found.FileSize != size {
		t.Fatalf("file size = %d, want %d", found.FileSize, size)
	}
	if found.Text != name {
		t.Fatalf("message preview = %q, want %q", found.Text, name)
	}
	return found
}

func TestFileTransferBetweenAppsAndSave(t *testing.T) {
	appA, appB, connectionID, requestID := newConnectedApps(t)
	dir := t.TempDir()

	data := append([]byte{0, 1, 2, '\n'}, []byte("бинарные данные\r\n")...)
	src := filepath.Join(dir, "данные.bin")
	if err := os.WriteFile(src, data, 0o600); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "saved.bin")
	setDialogs(appA, pathDialogs(src, ""))
	setDialogs(appB, pathDialogs("", dst))

	if err := appA.SendFile(connectionID); err != nil {
		t.Fatalf("SendFile: %v", err)
	}
	incoming := waitForFile(t, appB, requestID, "данные.bin", int64(len(data)))
	if incoming.Outgoing {
		t.Fatal("incoming attachment marked outgoing")
	}
	outgoing := waitForFile(t, appA, connectionID, "данные.bin", int64(len(data)))
	if !outgoing.Outgoing {
		t.Fatal("outgoing attachment not marked outgoing")
	}

	setDialogs(appB, pathDialogs("", ""))
	if err := appB.SaveFile(incoming.ID); err != nil {
		t.Fatalf("cancelled SaveFile: %v", err)
	}
	if err := appB.OpenFile(incoming.ID); err == nil {
		t.Fatal("OpenFile after cancelled save succeeded")
	}
	if messageByID(t, appB, incoming.ID).FileAvailable {
		t.Fatal("cancelled save marked file available")
	}
	setDialogs(appB, pathDialogs("", dst))
	if err := appB.SaveFile(incoming.ID); err != nil {
		t.Fatalf("SaveFile: %v", err)
	}
	saved, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("read saved file: %v", err)
	}
	if !bytes.Equal(saved, data) {
		t.Fatal("saved file bytes differ from sent bytes")
	}

	if err := appB.SaveFile(incoming.ID); err == nil || !strings.Contains(err.Error(), "существует") {
		t.Fatalf("overwrite SaveFile error = %v, want existing file error", err)
	}
	after, err := os.ReadFile(dst)
	if err != nil || !bytes.Equal(after, data) {
		t.Fatalf("existing file was overwritten: %v", err)
	}

	if err := appA.SaveFile(outgoing.ID); err == nil || !strings.Contains(err.Error(), "входящий") {
		t.Fatalf("SaveFile outgoing error = %v, want incoming-only error", err)
	}
	if err := appB.SaveFile(999999); err == nil || !strings.Contains(err.Error(), "не найдено") {
		t.Fatalf("SaveFile missing error = %v, want not found error", err)
	}

	setDialogs(appA, pathDialogs("", ""))
	before := len(appA.Snapshot().Messages)
	if err := appA.SendFile(connectionID); err != nil {
		t.Fatalf("cancelled SendFile: %v", err)
	}
	if len(appA.Snapshot().Messages) != before {
		t.Fatal("cancelled file dialog added a message")
	}

	emptySrc := filepath.Join(dir, "empty.txt")
	if err := os.WriteFile(emptySrc, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	setDialogs(appA, pathDialogs(emptySrc, ""))
	if err := appA.SendFile(connectionID); err != nil {
		t.Fatalf("SendFile empty: %v", err)
	}
	empty := waitForFile(t, appB, requestID, "empty.txt", 0)
	emptyDst := filepath.Join(dir, "empty-saved.txt")
	setDialogs(appB, pathDialogs("", emptyDst))
	if err := appB.SaveFile(empty.ID); err != nil {
		t.Fatalf("SaveFile empty: %v", err)
	}
	info, err := os.Stat(emptyDst)
	if err != nil || info.Size() != 0 {
		t.Fatalf("saved empty file stat = %v, %v", info, err)
	}
}

func TestFileTransferMaxAttachmentSizeAndLimit(t *testing.T) {
	appA, appB, connectionID, requestID := newConnectedApps(t)
	dir := t.TempDir()

	data := make([]byte, domain.MaxAttachmentSize)
	for i := range data {
		data[i] = byte(i)
	}
	src := filepath.Join(dir, "max.bin")
	if err := os.WriteFile(src, data, 0o600); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "max-saved.bin")
	setDialogs(appA, pathDialogs(src, ""))
	setDialogs(appB, pathDialogs("", dst))
	if err := appA.SendFile(connectionID); err != nil {
		t.Fatalf("SendFile max: %v", err)
	}
	incoming := waitForFile(t, appB, requestID, "max.bin", domain.MaxAttachmentSize)
	if err := appB.SaveFile(incoming.ID); err != nil {
		t.Fatalf("SaveFile max: %v", err)
	}
	saved, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("read max saved: %v", err)
	}
	if !bytes.Equal(saved, data) {
		t.Fatal("max file bytes differ from sent bytes")
	}

	big := filepath.Join(dir, "too-big.bin")
	file, err := os.Create(big)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(domain.MaxAttachmentSize + 1); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	setDialogs(appA, pathDialogs(big, ""))
	before := len(appA.Snapshot().Messages)
	err = appA.SendFile(connectionID)
	if err == nil || !strings.Contains(err.Error(), "10 МиБ") {
		t.Fatalf("oversized SendFile error = %v, want size error", err)
	}
	if len(appA.Snapshot().Messages) != before {
		t.Fatal("oversized file added a message")
	}
}

func TestIncomingAttachmentStorageLimit(t *testing.T) {
	appA, appB, connectionID, requestID := newConnectedApps(t)
	appB.mu.Lock()
	appB.maxAttachmentBytes = 1024
	appB.mu.Unlock()
	dir := t.TempDir()
	first := filepath.Join(dir, "first.bin")
	second := filepath.Join(dir, "second.bin")
	if err := os.WriteFile(first, bytes.Repeat([]byte{1}, 700), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, bytes.Repeat([]byte{2}, 700), 0o600); err != nil {
		t.Fatal(err)
	}
	setDialogs(appA, pathDialogs(first, ""))
	setDialogs(appB, pathDialogs("", ""))
	if err := appA.SendFile(connectionID); err != nil {
		t.Fatalf("SendFile first: %v", err)
	}
	waitForFile(t, appB, requestID, "first.bin", 700)

	setDialogs(appA, pathDialogs(second, ""))
	if err := appA.SendFile(connectionID); err != nil {
		t.Fatalf("SendFile second: %v", err)
	}
	waitFor(t, 3*time.Second, "storage limit error", func() bool {
		return strings.Contains(appB.Snapshot().Error, "лимит")
	})
	for _, message := range appB.Snapshot().Messages {
		if message.FileName == "second.bin" {
			t.Fatal("attachment over storage limit was stored")
		}
	}
}

func TestFileOperationsSessionChange(t *testing.T) {
	t.Run("send after dialog", func(t *testing.T) {
		appA, _, connectionID, _ := newConnectedApps(t)
		src := filepath.Join(t.TempDir(), "late.bin")
		if err := os.WriteFile(src, []byte("late"), 0o600); err != nil {
			t.Fatal(err)
		}
		started := make(chan struct{})
		release := make(chan struct{})
		setDialogs(appA, &fakeFileDialogs{openFunc: func(string) (string, error) {
			close(started)
			<-release
			return src, nil
		}})
		done := make(chan error, 1)
		go func() { done <- appA.SendFile(connectionID) }()
		<-started
		next := appA.Snapshot().Settings
		next.SearchTimeout++
		if err := appA.SaveSettings(next); err != nil {
			close(release)
			t.Fatalf("SaveSettings: %v", err)
		}
		close(release)
		select {
		case err := <-done:
			if err == nil || !strings.Contains(err.Error(), "Сессия") {
				t.Fatalf("SendFile after session change = %v, want session error", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("SendFile did not return after dialog")
		}
		if messages := appA.Snapshot().Messages; len(messages) != 0 {
			t.Fatalf("messages after restart = %+v", messages)
		}
	})

	t.Run("save after dialog", func(t *testing.T) {
		appA, appB, connectionID, requestID := newConnectedApps(t)
		dir := t.TempDir()
		src := filepath.Join(dir, "data.bin")
		if err := os.WriteFile(src, []byte("payload"), 0o600); err != nil {
			t.Fatal(err)
		}
		setDialogs(appA, pathDialogs(src, ""))
		setDialogs(appB, pathDialogs("", ""))
		if err := appA.SendFile(connectionID); err != nil {
			t.Fatalf("SendFile: %v", err)
		}
		incoming := waitForFile(t, appB, requestID, "data.bin", 7)

		started := make(chan struct{})
		release := make(chan struct{})
		dst := filepath.Join(dir, "late-save.bin")
		setDialogs(appB, &fakeFileDialogs{saveFunc: func(string, string) (string, error) {
			close(started)
			<-release
			return dst, nil
		}})
		done := make(chan error, 1)
		go func() { done <- appB.SaveFile(incoming.ID) }()
		<-started
		next := appB.Snapshot().Settings
		next.SearchTimeout++
		if err := appB.SaveSettings(next); err != nil {
			close(release)
			t.Fatalf("SaveSettings: %v", err)
		}
		close(release)
		select {
		case err := <-done:
			if err == nil || !strings.Contains(err.Error(), "Сессия") {
				t.Fatalf("SaveFile after session change = %v, want session error", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("SaveFile did not return after dialog")
		}
		if _, err := os.Stat(dst); !os.IsNotExist(err) {
			t.Fatalf("file written after session change: %v", err)
		}
	})
}

func TestOpenFileUsesStoredLocalPathsForBothSides(t *testing.T) {
	appA, appB, connectionID, requestID := newConnectedApps(t)
	dir := t.TempDir()
	data := []byte("open attachment")
	src := filepath.Join(dir, "open.txt")
	if err := os.WriteFile(src, data, 0o600); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "opened-saved.txt")
	setDialogs(appA, pathDialogs(src, ""))
	setDialogs(appB, pathDialogs("", dst))

	var mu sync.Mutex
	var openedA, openedB []string
	setOpener(appA, func(path string) error {
		mu.Lock()
		openedA = append(openedA, path)
		mu.Unlock()
		return nil
	})
	setOpener(appB, func(path string) error {
		mu.Lock()
		openedB = append(openedB, path)
		mu.Unlock()
		return nil
	})

	if err := appA.SendFile(connectionID); err != nil {
		t.Fatalf("SendFile: %v", err)
	}
	outgoing := waitForFile(t, appA, connectionID, "open.txt", int64(len(data)))
	incoming := waitForFile(t, appB, requestID, "open.txt", int64(len(data)))
	if !messageByID(t, appA, outgoing.ID).FileAvailable {
		t.Fatal("outgoing attachment is not available")
	}
	if messageByID(t, appB, incoming.ID).FileAvailable {
		t.Fatal("incoming attachment available before save")
	}

	if err := appB.OpenFile(incoming.ID); err == nil {
		t.Fatal("incoming unsaved attachment opened")
	}
	if err := appA.OpenFile(outgoing.ID); err != nil {
		t.Fatalf("OpenFile outgoing: %v", err)
	}
	if err := appB.SaveFile(incoming.ID); err != nil {
		t.Fatalf("SaveFile: %v", err)
	}
	if !messageByID(t, appB, incoming.ID).FileAvailable {
		t.Fatal("saved incoming attachment is not available")
	}
	if err := appB.OpenFile(incoming.ID); err != nil {
		t.Fatalf("OpenFile incoming: %v", err)
	}

	mu.Lock()
	gotA := slices.Clone(openedA)
	gotB := slices.Clone(openedB)
	mu.Unlock()
	if !slices.Equal(gotA, []string{src}) {
		t.Fatalf("opened outgoing paths = %q, want [%q]", gotA, src)
	}
	if !slices.Equal(gotB, []string{dst}) {
		t.Fatalf("opened incoming paths = %q, want [%q]", gotB, dst)
	}

	for _, app := range []*App{appA, appB} {
		encoded, err := json.Marshal(app.Snapshot())
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(encoded), dir) {
			t.Fatalf("snapshot leaks local path: %s", encoded)
		}
	}

	sentinel := errors.New("open failed")
	setOpener(appA, func(string) error { return sentinel })
	if err := appA.OpenFile(outgoing.ID); !errors.Is(err, sentinel) {
		t.Fatalf("OpenFile opener error = %v, want %v", err, sentinel)
	}
}

func TestAttachmentAvailabilityResetsAfterFileDeleted(t *testing.T) {
	appA, appB, connectionID, requestID := newConnectedApps(t)
	dir := t.TempDir()
	data := []byte("payload for resave")
	src := filepath.Join(dir, "original.txt")
	if err := os.WriteFile(src, data, 0o600); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "first-save.txt")
	dst2 := filepath.Join(dir, "second-save.txt")
	setDialogs(appA, pathDialogs(src, ""))
	saveDialog := &fakeFileDialogs{saveFunc: func(string, string) (string, error) { return dst, nil }}
	setDialogs(appB, saveDialog)

	var mu sync.Mutex
	var openedA, openedB []string
	setOpener(appA, func(path string) error {
		mu.Lock()
		openedA = append(openedA, path)
		mu.Unlock()
		return nil
	})
	setOpener(appB, func(path string) error {
		mu.Lock()
		openedB = append(openedB, path)
		mu.Unlock()
		return nil
	})

	if err := appA.SendFile(connectionID); err != nil {
		t.Fatalf("SendFile: %v", err)
	}
	outgoing := waitForFile(t, appA, connectionID, "original.txt", int64(len(data)))
	incoming := waitForFile(t, appB, requestID, "original.txt", int64(len(data)))
	if err := appB.SaveFile(incoming.ID); err != nil {
		t.Fatalf("SaveFile: %v", err)
	}
	if !messageByID(t, appB, incoming.ID).FileAvailable {
		t.Fatal("saved attachment not available")
	}

	saveDialog.mu.Lock()
	beforeSaveCalls := saveDialog.saveCalls
	saveDialog.mu.Unlock()
	if err := appB.SaveFile(incoming.ID); err == nil || !strings.Contains(err.Error(), "сохранён") {
		t.Fatalf("repeat SaveFile error = %v, want already-saved error", err)
	}
	saveDialog.mu.Lock()
	afterSaveCalls := saveDialog.saveCalls
	saveDialog.mu.Unlock()
	if afterSaveCalls != beforeSaveCalls {
		t.Fatal("repeat SaveFile opened dialog while file exists")
	}

	revisionBefore := appB.Snapshot().Revision
	if err := os.Remove(dst); err != nil {
		t.Fatal(err)
	}
	if err := appB.OpenFile(incoming.ID); err == nil {
		t.Fatal("OpenFile after deletion succeeded")
	}
	stateB := appB.Snapshot()
	if stateB.Revision <= revisionBefore {
		t.Fatalf("revision = %d, want > %d", stateB.Revision, revisionBefore)
	}
	if messageByID(t, appB, incoming.ID).FileAvailable {
		t.Fatal("missing file still available")
	}
	mu.Lock()
	if len(openedB) != 0 {
		t.Fatalf("opener called for deleted incoming file: %q", openedB)
	}
	mu.Unlock()

	setDialogs(appB, pathDialogs("", dst2))
	if err := appB.SaveFile(incoming.ID); err != nil {
		t.Fatalf("resave after deletion: %v", err)
	}
	if !messageByID(t, appB, incoming.ID).FileAvailable {
		t.Fatal("resaved attachment not available")
	}
	saved, err := os.ReadFile(dst2)
	if err != nil || !bytes.Equal(saved, data) {
		t.Fatalf("resaved file = %q, %v", saved, err)
	}
	if err := appB.OpenFile(incoming.ID); err != nil {
		t.Fatalf("OpenFile after resave: %v", err)
	}
	mu.Lock()
	if !slices.Equal(openedB, []string{dst2}) {
		t.Fatalf("opened incoming paths = %q, want [%q]", openedB, dst2)
	}
	mu.Unlock()

	dst3 := filepath.Join(dir, "third-save.txt")
	revisionBefore = appB.Snapshot().Revision
	if err := os.Remove(dst2); err != nil {
		t.Fatal(err)
	}
	setDialogs(appB, pathDialogs("", dst3))
	if err := appB.SaveFile(incoming.ID); err != nil {
		t.Fatalf("resave without OpenFile after deletion: %v", err)
	}
	stateB = appB.Snapshot()
	if stateB.Revision <= revisionBefore {
		t.Fatalf("revision = %d, want > %d", stateB.Revision, revisionBefore)
	}
	if !messageByID(t, appB, incoming.ID).FileAvailable {
		t.Fatal("resaved attachment after SaveFile reset not available")
	}
	if saved, err := os.ReadFile(dst3); err != nil || !bytes.Equal(saved, data) {
		t.Fatalf("third saved file = %q, %v", saved, err)
	}

	revisionBefore = appA.Snapshot().Revision
	if err := os.Remove(src); err != nil {
		t.Fatal(err)
	}
	if err := appA.OpenFile(outgoing.ID); err == nil {
		t.Fatal("OpenFile deleted outgoing succeeded")
	}
	stateA := appA.Snapshot()
	if stateA.Revision <= revisionBefore {
		t.Fatalf("revision = %d, want > %d", stateA.Revision, revisionBefore)
	}
	if messageByID(t, appA, outgoing.ID).FileAvailable {
		t.Fatal("missing outgoing file still available")
	}
	mu.Lock()
	if len(openedA) != 0 {
		t.Fatalf("opener called for deleted outgoing file: %q", openedA)
	}
	mu.Unlock()
}

func TestOpenFileRejectsExecutableAttachments(t *testing.T) {
	appA, appB, connectionID, requestID := newConnectedApps(t)
	dir := t.TempDir()
	cases := []struct {
		name string
		mode os.FileMode
	}{
		{name: "program.exe", mode: 0o600},
		{name: "script.bat", mode: 0o600},
		{name: "link.lnk", mode: 0o600},
		{name: "launcher.desktop", mode: 0o600},
		{name: "shell.sh", mode: 0o600},
		{name: "script.py", mode: 0o600},
		{name: "script.pyw", mode: 0o600},
		{name: "library.dll", mode: 0o600},
		{name: "control.ocx", mode: 0o600},
		{name: "app.apk", mode: 0o600},
		{name: "package.deb", mode: 0o600},
		{name: "package.rpm", mode: 0o600},
		{name: "payload", mode: 0o755},
	}

	var opened int
	setOpener(appA, func(string) error {
		opened++
		return nil
	})
	setOpener(appB, func(string) error {
		opened++
		return nil
	})

	for _, tc := range cases {
		path := filepath.Join(dir, tc.name)
		if err := os.WriteFile(path, []byte("executable payload"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, tc.mode); err != nil {
			t.Fatal(err)
		}
		setDialogs(appA, pathDialogs(path, ""))
		if err := appA.SendFile(connectionID); err != nil {
			t.Fatalf("SendFile %s: %v", tc.name, err)
		}
		outgoing := waitForFile(t, appA, connectionID, tc.name, int64(len("executable payload")))
		if err := appA.OpenFile(outgoing.ID); err == nil || !strings.Contains(err.Error(), "Исполняемые") {
			t.Fatalf("OpenFile %s error = %v, want executable rejection", tc.name, err)
		}
		if tc.name == "program.exe" {
			incoming := waitForFile(t, appB, requestID, tc.name, int64(len("executable payload")))
			dst := filepath.Join(dir, "saved.exe")
			setDialogs(appB, pathDialogs("", dst))
			if err := appB.SaveFile(incoming.ID); err != nil {
				t.Fatalf("SaveFile %s: %v", tc.name, err)
			}
			if err := appB.OpenFile(incoming.ID); err == nil || !strings.Contains(err.Error(), "Исполняемые") {
				t.Fatalf("OpenFile incoming %s error = %v, want executable rejection", tc.name, err)
			}
		}
	}
	if opened != 0 {
		t.Fatalf("opener called %d times for executable attachments", opened)
	}
}

func TestOpenWithSystemAppReportsFastFailureAndDoesNotWaitForViewer(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses fake xdg-open")
	}
	appA, _, connectionID, _ := newConnectedApps(t)
	dir := t.TempDir()
	data := []byte("open via system")
	src := filepath.Join(dir, "doc.txt")
	if err := os.WriteFile(src, data, 0o600); err != nil {
		t.Fatal(err)
	}
	setDialogs(appA, pathDialogs(src, ""))
	if err := appA.SendFile(connectionID); err != nil {
		t.Fatalf("SendFile: %v", err)
	}
	outgoing := waitForFile(t, appA, connectionID, "doc.txt", int64(len(data)))

	writeOpener := func(script, argFile string) string {
		t.Helper()
		binDir := t.TempDir()
		content := fmt.Sprintf("#!/bin/sh\nprintf '%%s' \"$1\" > %q\n%s\n", argFile, script)
		if err := os.WriteFile(filepath.Join(binDir, "xdg-open"), []byte(content), 0o700); err != nil {
			t.Fatal(err)
		}
		return binDir
	}

	fastArg := filepath.Join(dir, "fast-arg")
	fastBin := writeOpener("exit 1", fastArg)
	t.Setenv("PATH", fastBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	started := time.Now()
	err := appA.OpenFile(outgoing.ID)
	elapsed := time.Since(started)
	if err == nil || !strings.Contains(err.Error(), "Не удалось открыть файл") {
		t.Fatalf("OpenFile fast failure error = %v, want open error", err)
	}
	if elapsed > time.Second {
		t.Fatalf("fast failure took too long: %v", elapsed)
	}
	if got, err := os.ReadFile(fastArg); err != nil || string(got) != src {
		t.Fatalf("fast opener arg = %q, %v; want %q", got, err, src)
	}

	longArg := filepath.Join(dir, "long-arg")
	longBin := writeOpener("sleep 2\nexit 0", longArg)
	t.Setenv("PATH", longBin+string(os.PathListSeparator)+os.Getenv("PATH"))
	started = time.Now()
	if err := appA.OpenFile(outgoing.ID); err != nil {
		t.Fatalf("OpenFile long viewer: %v", err)
	}
	elapsed = time.Since(started)
	if elapsed > time.Second {
		t.Fatalf("OpenFile waited for long viewer: %v", elapsed)
	}
	waitFor(t, 2*time.Second, "long viewer start", func() bool {
		got, err := os.ReadFile(longArg)
		return err == nil && string(got) == src
	})
}

func TestTrimmedMessagesDropLocalPaths(t *testing.T) {
	app, _ := newTestApp(t)
	file := filepath.Join(t.TempDir(), "old.txt")
	if err := os.WriteFile(file, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	attachment, err := domain.NewAttachment("old.txt", []byte("old"))
	if err != nil {
		t.Fatal(err)
	}
	app.mu.Lock()
	for range maxMessages {
		app.appendMessageLocked("1", "x", true)
	}
	id := app.appendAttachmentMessageLocked("1", attachment, false)
	app.setAttachmentPathLocked(id, file)
	available := app.messages[len(app.messages)-1].FileAvailable
	for range maxMessages {
		app.appendMessageLocked("1", "y", true)
	}
	_, hasPath := app.attachmentPaths[id]
	app.mu.Unlock()
	if !available {
		t.Fatal("attachment path was not stored")
	}
	if hasPath {
		t.Fatal("trimmed attachment path was kept")
	}
}
