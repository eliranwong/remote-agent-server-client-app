package main

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"remote-agent-desktop/internal/update"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App holds desktop lifecycle hooks and Wails-bound methods.
type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetPlatform returns the desktop wrapper identifier.
func (a *App) GetPlatform() string {
	return "wails-desktop"
}

func appDataDir() string {
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "RemoteAgentClient")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".remote-agent-client")
	}
	return os.TempDir()
}

// CheckAppUpdate compares this desktop binary against the published archive on GitHub.
func (a *App) CheckAppUpdate() update.Status {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return update.Check(ctx, appDataDir())
}

// ApplyAppUpdate downloads the published archive, schedules an atomic swap on exit,
// and quits the app so the updater can relaunch the new version.
// Returns an empty string on success, or an error message on failure.
func (a *App) ApplyAppUpdate() string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := update.Apply(ctx, appDataDir()); err != nil {
		return err.Error()
	}
	go func() {
		time.Sleep(400 * time.Millisecond)
		if a.ctx != nil {
			runtime.Quit(a.ctx)
		}
	}()
	return ""
}
