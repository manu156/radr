package main

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"os/user"
	"strconv"
	"strings"
	"sync"

	"linux-desktop-app/core/db"
	"linux-desktop-app/core/detectors"
	"linux-desktop-app/core/models"
	"linux-desktop-app/core/trackers"

	"github.com/getlantern/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx         context.Context
	cancel      context.CancelFunc
	alertChan   chan models.Alert
	stopOnce    sync.Once
	wg          sync.WaitGroup
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		alertChan: make(chan models.Alert, 100),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// Using a separate context for goroutines so we can cancel them explicitly
	// during systray shutdown if needed, though wails context is fine too.
	routineCtx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel

	// Initialize Local SQLite Database
	db.InitDB("app.db")

	// Start Background Daemon Routines
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		trackers.StartSystemTracker(routineCtx)
	}()

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		sensitiveFiles := []string{"/etc/passwd", "/etc/shadow", "/etc/ssh"}
		trackers.StartFileTracker(routineCtx, sensitiveFiles, a.alertChan)
	}()

	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		detectors.StartSystemDetectors(routineCtx, a.alertChan)
	}()

	// Start Alert Handler Routine
	a.wg.Add(1)
	go a.handleAlerts(routineCtx)

	// Start Systray
	go a.setupSystray()
}

// setupSystray initializes the system tray icon using getlantern/systray
func (a *App) setupSystray() {
	systray.Run(func() {
		systray.SetTitle("SecDashboard")
		systray.SetTooltip("Linux SecDashboard is running")

		// Typically we would use an icon bytes here, but for simplicity text works on some DEs,
		// or we can set an empty icon. The Wails icon is passed in main.go
		if len(icon) > 0 {
			systray.SetIcon(icon)
		}

		mShow := systray.AddMenuItem("Show Dashboard", "Open the UI dashboard")
		mQuit := systray.AddMenuItem("Quit", "Quit the whole app")

		go func() {
			for {
				select {
				case <-mShow.ClickedCh:
					// Show the window using Wails runtime
					if a.ctx != nil {
						runtime.WindowShow(a.ctx)
					}
				case <-mQuit.ClickedCh:
					// Fully quit Wails
					if a.ctx != nil {
						runtime.Quit(a.ctx)
					}
					systray.Quit()
					return
				}
			}
		}()
	}, func() {
		// onExit
	})
}

// emitSudoDBusNotification executes notify-send as the logged in user to bypass root DBus issues
func emitSudoDBusNotification(title, message string) error {
	// If we are root, we need to find the active display user
	u, err := user.Current()
	if err != nil {
		return err
	}

	if u.Uid == "0" {
		// Attempt to find the user running the X11/Wayland session
		out, err := exec.Command("w", "-hs").Output()
		if err == nil {
			lines := strings.Split(string(out), "\n")
			if len(lines) > 0 && len(lines[0]) > 0 {
				fields := strings.Fields(lines[0])
				if len(fields) > 0 {
					username := fields[0]
					// Find user id
					realUser, err := user.Lookup(username)
					if err == nil {
						uid, _ := strconv.Atoi(realUser.Uid)

						// Run notify-send as that user
						// sudo -u username DISPLAY=:0 DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/UID/bus notify-send ...
						dbusAddr := fmt.Sprintf("unix:path=/run/user/%d/bus", uid)
						cmd := exec.Command("su", "-", username, "-c", fmt.Sprintf("DISPLAY=:0 DBUS_SESSION_BUS_ADDRESS=%s notify-send '%s' '%s'", dbusAddr, title, message))
						return cmd.Run()
					}
				}
			}
		}
	}

	// Fallback to normal execution if not root or finding user failed
	cmd := exec.Command("notify-send", title, message)
	return cmd.Run()
}

func (a *App) handleAlerts(ctx context.Context) {
	defer a.wg.Done()
	for {
		select {
		case <-ctx.Done(): // Context cancelled means app is shutting down
			return
		case alert := <-a.alertChan:
			// 1. Emit OS Notification via custom root-compatible method
			err := emitSudoDBusNotification("Security Alert: "+alert.AlertType, alert.Message)
			if err != nil {
				log.Printf("Failed to emit OS notification: %v", err)
			}

			// 2. Emit Wails Event to Frontend Dashboard (so the UI updates immediately if open)
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, "new_alert", alert)
			}
		}
	}
}

func (a *App) shutdown(ctx context.Context) {
	// Cancel all background routines
	if a.cancel != nil {
		a.cancel()
	}
	a.wg.Wait()
}

// GetLatestStats fetches the latest stats for the Dashboard UI
func (a *App) GetLatestStats() models.SystemStatLog {
	var stat models.SystemStatLog
	if err := db.DB.Order("created_at desc").First(&stat).Error; err != nil {
		return models.SystemStatLog{}
	}
	return stat
}

// GetRecentAlerts fetches the latest anomalies
func (a *App) GetRecentAlerts() []models.Alert {
	var alerts []models.Alert
	db.DB.Order("created_at desc").Limit(50).Find(&alerts)
	return alerts
}

// GetRecentLogs fetches the latest file events
func (a *App) GetRecentLogs() []models.FileAccessLog {
	var logs []models.FileAccessLog
	db.DB.Order("created_at desc").Limit(50).Find(&logs)
	return logs
}

// Greet returns a greeting for the given name (default Wails method)
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}
