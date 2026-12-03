//go:build !windows

package main

// Away from Windows sdt-lab runs in a terminal or as a service (its log on
// stderr, in journald under systemd): no tray icon, no log file.

var console, noConsole = true, false

type trayConfig struct {
	url, logFile, dataDir string
	active                func() int
	quit                  func()
	stopped               chan struct{}
	welcome               bool
}

type tray struct{}

func startTray(trayConfig) *tray      { return nil }
func (t *tray) close()                {}
func logToFile(dataDir string) string { return "" }
func alert(msg string) bool           { return false }
