package desktop

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Weit145/local-sender/internal/domain"
)

var openProcessWait = 300 * time.Millisecond

func fileOperationError(err error) error {
	switch {
	case errors.Is(err, errNotRunning):
		return errors.New("Сеть недоступна. Проверьте параметры в настройках.")
	case errors.Is(err, domain.ErrAttachmentTooLarge):
		return errors.New("Файл больше 10 МиБ.")
	case errors.Is(err, domain.ErrInvalidAttachment):
		return errors.New("Недопустимое имя или размер файла.")
	case errors.Is(err, domain.ErrNotFound):
		return errors.New("Соединение не найдено.")
	case errors.Is(err, domain.ErrNotReady):
		return errors.New("Соединение ещё не установлено.")
	case errors.Is(err, domain.ErrConnectDone):
		return errors.New("Соединение завершено.")
	case errors.Is(err, context.Canceled):
		return errors.New("Отправка отменена.")
	case errors.Is(err, context.DeadlineExceeded):
		return errors.New("Время ожидания истекло. Попробуйте ещё раз.")
	default:
		return fmt.Errorf("Не удалось отправить файл: %w", err)
	}
}

func readLocalAttachment(path string) (domain.Attachment, error) {
	info, err := os.Stat(path)
	if err != nil {
		return domain.Attachment{}, fmt.Errorf("Не удалось прочитать файл: %w", err)
	}
	if !info.Mode().IsRegular() {
		return domain.Attachment{}, errors.New("Можно отправить только обычный файл.")
	}
	if info.Size() > domain.MaxAttachmentSize {
		return domain.Attachment{}, errors.New("Файл больше 10 МиБ.")
	}
	file, err := os.Open(path)
	if err != nil {
		return domain.Attachment{}, fmt.Errorf("Не удалось открыть файл: %w", err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, domain.MaxAttachmentSize+1))
	if err != nil {
		return domain.Attachment{}, fmt.Errorf("Не удалось прочитать файл: %w", err)
	}
	if len(data) > domain.MaxAttachmentSize {
		return domain.Attachment{}, errors.New("Файл больше 10 МиБ.")
	}
	attachment, err := domain.NewAttachment(filepath.Base(path), data)
	if err != nil {
		if errors.Is(err, domain.ErrAttachmentTooLarge) {
			return domain.Attachment{}, errors.New("Файл больше 10 МиБ.")
		}
		return domain.Attachment{}, errors.New("Недопустимое имя файла.")
	}
	return attachment, nil
}

func writeNewFile(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return errors.New("Файл с таким именем уже существует. Выберите другое имя.")
		}
		return fmt.Errorf("Не удалось создать файл: %w", err)
	}
	var writeErr error
	if len(data) > 0 {
		_, writeErr = file.Write(data)
	}
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(path)
		if writeErr != nil {
			return fmt.Errorf("Не удалось записать файл: %w", writeErr)
		}
		return fmt.Errorf("Не удалось закрыть файл: %w", closeErr)
	}
	return nil
}

func (a *App) messageLocked(id uint64) (Message, bool) {
	for _, message := range a.messages {
		if message.ID == id {
			return message, true
		}
	}
	return Message{}, false
}

var blockedAttachmentExtensions = map[string]struct{}{
	".app":               {},
	".appimage":          {},
	".apk":               {},
	".bash":              {},
	".bat":               {},
	".cmd":               {},
	".com":               {},
	".command":           {},
	".cpl":               {},
	".deb":               {},
	".desktop":           {},
	".dll":               {},
	".dmg":               {},
	".exe":               {},
	".fish":              {},
	".gadget":            {},
	".hta":               {},
	".iqy":               {},
	".jar":               {},
	".js":                {},
	".jse":               {},
	".ksh":               {},
	".lnk":               {},
	".lua":               {},
	".msc":               {},
	".msi":               {},
	".msp":               {},
	".ocx":               {},
	".php":               {},
	".pif":               {},
	".pkg":               {},
	".pl":                {},
	".ps1":               {},
	".psm1":              {},
	".py":                {},
	".pyw":               {},
	".rb":                {},
	".reg":               {},
	".rpm":               {},
	".run":               {},
	".scf":               {},
	".scpt":              {},
	".scr":               {},
	".settingcontent-ms": {},
	".sh":                {},
	".url":               {},
	".vbe":               {},
	".vbs":               {},
	".website":           {},
	".workflow":          {},
	".wsf":               {},
	".wsh":               {},
	".zsh":               {},
}

func isExecutableAttachment(path string, info os.FileInfo) bool {
	if info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
		return true
	}
	_, blocked := blockedAttachmentExtensions[strings.ToLower(filepath.Ext(path))]
	return blocked
}

func (a *App) setAttachmentPathLocked(messageID uint64, path string) {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	for i := range a.messages {
		if a.messages[i].ID == messageID {
			a.attachmentPaths[messageID] = path
			a.messages[i].FileAvailable = true
			return
		}
	}
}

func (a *App) clearAttachmentPathLocked(messageID uint64, path string) bool {
	stored, ok := a.attachmentPaths[messageID]
	if !ok || stored != path {
		return false
	}
	delete(a.attachmentPaths, messageID)
	for i := range a.messages {
		if a.messages[i].ID == messageID {
			a.messages[i].FileAvailable = false
			return true
		}
	}
	return true
}

func openWithSystemApp(path string) error {
	var (
		command string
		args    []string
	)
	switch runtime.GOOS {
	case "windows":
		command = "rundll32.exe"
		args = []string{"url.dll,FileProtocolHandler", path}
	case "darwin":
		command = "open"
		args = []string{path}
	default:
		command = "xdg-open"
		args = []string{path}
	}
	cmd := exec.Command(command, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	timer := time.NewTimer(openProcessWait)
	defer timer.Stop()
	select {
	case err := <-done:
		return err
	case <-timer.C:
		return nil
	}
}

// SendFile chooses a local file and sends it after the native dialog closes,
// so the dialog and file I/O never hold App locks.
func (a *App) SendFile(connectionID string) error {
	connectionID = strings.TrimSpace(connectionID)
	a.mu.Lock()
	ready := !a.closed && a.running && a.service != nil
	connection, connected := a.connections[connectionID]
	service := a.service
	generation := a.generation
	dialogs := a.dialogs
	a.mu.Unlock()
	if !ready {
		return fileOperationError(errNotRunning)
	}
	if !connected || connection.Status != statusConnected {
		return errors.New("Соединение не установлено.")
	}
	if dialogs == nil {
		dialogs = wailsFileDialogs{}
	}
	path, err := dialogs.OpenFile("Выберите файл для отправки")
	if err != nil {
		return fmt.Errorf("Не удалось открыть выбор файла: %w", err)
	}
	if path == "" {
		return nil
	}
	attachment, err := readLocalAttachment(path)
	if err != nil {
		return err
	}

	h, err := a.begin("send:" + connectionID)
	if err != nil {
		return fileOperationError(err)
	}
	defer h.finish()
	a.mu.Lock()
	sameSession := !a.closed && a.service == service && a.generation == generation
	a.mu.Unlock()
	if !sameSession {
		return errors.New("Сессия была перезапущена. Повторите отправку.")
	}
	device, err := a.resolveDevice(h.ctx, h.service, connectionID)
	if err != nil {
		return err
	}
	if err := h.service.SendFile(h.ctx, device, attachment.Name(), attachment.Data()); err != nil {
		return fileOperationError(err)
	}
	a.mu.Lock()
	if a.service == h.service {
		id := a.appendAttachmentMessageLocked(device.Id().String(), attachment, true)
		a.setAttachmentPathLocked(id, path)
	}
	a.mu.Unlock()
	return nil
}

// OpenFile opens a stored local attachment with the system application.
// The caller only supplies a message ID; paths never come from the UI or network.
func (a *App) OpenFile(messageID uint64) error {
	a.mu.Lock()
	if a.closed || !a.running || a.service == nil {
		a.mu.Unlock()
		return fileOperationError(errNotRunning)
	}
	message, ok := a.messageLocked(messageID)
	path, hasPath := a.attachmentPaths[messageID]
	opener := a.openFile
	a.mu.Unlock()
	if !ok || message.FileName == "" {
		return errors.New("Вложение не найдено.")
	}
	if !hasPath {
		return errors.New("Файл недоступен. Возможно, он был удалён.")
	}
	if opener == nil {
		opener = openWithSystemApp
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		a.mu.Lock()
		cleared := a.clearAttachmentPathLocked(messageID, path)
		a.mu.Unlock()
		if cleared {
			a.publish()
		}
		return errors.New("Файл больше не доступен. Возможно, он был удалён.")
	}
	if isExecutableAttachment(path, info) {
		return errors.New("Исполняемые файлы нельзя открыть.")
	}
	if err := opener(path); err != nil {
		return fmt.Errorf("Не удалось открыть файл: %w", err)
	}
	return nil
}

// SaveFile asks where to save an incoming attachment and writes a new file
// without overwriting an existing one.
func (a *App) SaveFile(messageID uint64) error {
	a.mu.Lock()
	if a.closed || !a.running || a.service == nil {
		a.mu.Unlock()
		return fileOperationError(errNotRunning)
	}
	message, ok := a.messageLocked(messageID)
	data, hasData := a.attachments[messageID]
	storedPath, hasPath := a.attachmentPaths[messageID]
	service := a.service
	generation := a.generation
	dialogs := a.dialogs
	a.mu.Unlock()
	if !ok || message.FileName == "" {
		return errors.New("Вложение не найдено.")
	}
	if message.Outgoing {
		return errors.New("Можно сохранить только входящий файл.")
	}
	if !hasData {
		return errors.New("Файл недоступен для сохранения.")
	}
	if hasPath {
		info, err := os.Stat(storedPath)
		if err == nil && info.Mode().IsRegular() {
			return errors.New("Файл уже сохранён и существует. Удалите его, чтобы сохранить снова.")
		}
		a.mu.Lock()
		cleared := a.clearAttachmentPathLocked(messageID, storedPath)
		a.mu.Unlock()
		if cleared {
			a.publish()
		}
	}
	if dialogs == nil {
		dialogs = wailsFileDialogs{}
	}
	path, err := dialogs.SaveFile("Сохранить файл", message.FileName)
	if err != nil {
		return fmt.Errorf("Не удалось открыть выбор места сохранения: %w", err)
	}
	if path == "" {
		return nil
	}
	a.mu.Lock()
	closed := a.closed
	sameSession := !closed && a.running && a.service == service && a.generation == generation
	if sameSession {
		currentMessage, messageExists := a.messageLocked(messageID)
		currentData, dataExists := a.attachments[messageID]
		_, pathExists := a.attachmentPaths[messageID]
		sameSession = messageExists && !currentMessage.Outgoing &&
			currentMessage.FileName == message.FileName &&
			dataExists && len(currentData) == len(data) && !pathExists
	}
	a.mu.Unlock()
	if closed {
		return errors.New("Приложение закрывается.")
	}
	if !sameSession {
		return errors.New("Сессия была перезапущена. Повторите попытку.")
	}
	if err := writeNewFile(path, data); err != nil {
		return err
	}
	a.mu.Lock()
	closed = a.closed
	sameSession = !closed && a.running && a.service == service && a.generation == generation
	if sameSession {
		currentMessage, messageExists := a.messageLocked(messageID)
		currentData, dataExists := a.attachments[messageID]
		_, pathExists := a.attachmentPaths[messageID]
		sameSession = messageExists && !currentMessage.Outgoing &&
			currentMessage.FileName == message.FileName &&
			dataExists && len(currentData) == len(data) && !pathExists
		if sameSession {
			a.setAttachmentPathLocked(messageID, path)
		}
	}
	a.mu.Unlock()
	if !sameSession {
		_ = os.Remove(path)
		if closed {
			return errors.New("Приложение закрывается.")
		}
		return errors.New("Сессия была перезапущена. Повторите попытку.")
	}
	a.publish()
	return nil
}
