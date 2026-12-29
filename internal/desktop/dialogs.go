package desktop

import (
	"errors"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type fileDialogs interface {
	OpenFile(title string) (string, error)
	SaveFile(title, defaultName string) (string, error)
}

type wailsFileDialogs struct{}

func (wailsFileDialogs) OpenFile(title string) (string, error) {
	app := application.Get()
	if app == nil {
		return "", errors.New("приложение ещё не запущено")
	}
	dialog := app.Dialog.OpenFile().
		SetTitle(title).
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AllowsOtherFileTypes(true)
	if window, ok := app.Window.GetByName("main"); ok {
		dialog.AttachToWindow(window)
	}
	return dialog.PromptForSingleSelection()
}

func (wailsFileDialogs) SaveFile(title, defaultName string) (string, error) {
	app := application.Get()
	if app == nil {
		return "", errors.New("приложение ещё не запущено")
	}
	options := &application.SaveFileDialogOptions{
		Title:                title,
		Filename:             defaultName,
		CanCreateDirectories: true,
		AllowOtherFileTypes:  true,
	}
	if window, ok := app.Window.GetByName("main"); ok {
		options.Window = window
	}
	return app.Dialog.SaveFileWithOptions(options).PromptForSingleSelection()
}
