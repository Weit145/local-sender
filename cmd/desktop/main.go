package main

import (
	"log"

	"github.com/Weit145/local-sender/frontend"
	"github.com/Weit145/local-sender/internal/appicon"
	"github.com/Weit145/local-sender/internal/desktop"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func main() {
	path, err := desktop.ConfigPath()
	if err != nil {
		log.Fatal(err)
	}
	var app *application.App
	service := desktop.New(path, func(state desktop.State) { app.Event.Emit("sender:state", state) })
	app = application.New(application.Options{
		Name:        "Local Sender",
		Description: "Устройства рядом. Сообщения напрямую.",
		Icon:        appicon.PNG,
		Services:    []application.Service{application.NewService(service)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(frontend.Assets())},
		OnShutdown:  service.Close,
		Linux:       application.LinuxOptions{ApplicationID: appicon.ID, ProgramName: appicon.ID},
	})

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Local Sender", Name: "main", Width: 560, Height: 640, MinWidth: 500, MinHeight: 560, URL: "/",
		BackgroundColour: application.NewRGB(5, 10, 7),
		// Accelerated WebKit compositing can leave the window blank on Linux/EGL.
		Linux: application.LinuxWindow{WebviewGpuPolicy: application.WebviewGpuPolicyNever, Icon: appicon.PNG},
	})

	// Closing the window hides it in the tray; exiting is done from the tray menu.
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		window.Hide()
		e.Cancel()
	})

	tray := app.SystemTray.New()
	tray.SetIcon(appicon.PNG)
	tray.SetTooltip("Local Sender")
	tray.AttachWindow(window)
	menu := app.Menu.New()
	menu.Add("Показать/скрыть окно").OnClick(func(*application.Context) { tray.ToggleWindow() })
	menu.AddSeparator()
	menu.Add("Выход").OnClick(func(*application.Context) { app.Quit() })
	tray.SetMenu(menu)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
