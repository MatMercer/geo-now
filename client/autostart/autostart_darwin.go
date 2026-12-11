package autostart

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework ServiceManagement
#include <stdlib.h>

int smAvailable(void);
int smStatus(void);
int smRegister(char **err);
int smUnregister(char **err);
void smOpenLoginItemsSettings(void);
*/
import "C"

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"
)

// On macOS 13+, a program running from a .app bundle registers itself with
// Service Management (SMAppService.mainApp): it then shows by name in System
// Settings > General > Login Items, where the user can turn it off. A bare
// executable (go build, go run) has no bundle to register, so it gets a
// LaunchAgent in ~/Library/LaunchAgents instead.

// SMAppServiceStatus values.
const (
	smNotRegistered    = 0
	smEnabled          = 1
	smRequiresApproval = 2
	smNotFound         = 3
)

// useServiceManagement reports whether exe runs from an app bundle on a
// macOS version that has SMAppService.
func useServiceManagement(exe string) bool {
	return strings.Contains(exe, ".app/Contents/MacOS/") && C.smAvailable() == 1
}

func (a App) enable(exe string) error {
	if !useServiceManagement(exe) {
		return a.writeLaunchAgent(exe)
	}
	if err := call(func(e **C.char) C.int { return C.smRegister(e) }); err != nil {
		return fmt.Errorf("autostart: register login item: %w", err)
	}
	// A LaunchAgent left by an earlier, unbundled run would start a second
	// copy at login.
	a.removeLaunchAgent()
	if C.smStatus() == smRequiresApproval {
		C.smOpenLoginItemsSettings()
		return ErrNeedsApproval
	}
	return nil
}

func (a App) disable() error {
	exe, err := executable()
	if err != nil {
		return err
	}
	if useServiceManagement(exe) {
		if status := C.smStatus(); status != smNotRegistered && status != smNotFound {
			if err := call(func(e **C.char) C.int { return C.smUnregister(e) }); err != nil {
				return fmt.Errorf("autostart: unregister login item: %w", err)
			}
		}
	}
	if err := a.removeLaunchAgent(); err != nil {
		return fmt.Errorf("autostart: %w", err)
	}
	return nil
}

func (a App) isEnabled() (bool, error) {
	exe, err := executable()
	if err != nil {
		return false, err
	}
	if useServiceManagement(exe) {
		return C.smStatus() == smEnabled, nil
	}
	_, err = os.Stat(a.launchAgentPath())
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// call runs a Service Management function that reports failure through an
// error string.
func call(fn func(**C.char) C.int) error {
	var cerr *C.char
	if fn(&cerr) == 1 {
		return nil
	}
	defer C.free(unsafe.Pointer(cerr))
	return errors.New(C.GoString(cerr))
}

func (a App) launchAgentPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", a.ID+".plist")
}

func (a App) writeLaunchAgent(exe string) error {
	path := a.launchAgentPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("autostart: %w", err)
	}
	if err := os.WriteFile(path, launchAgentPlist(a.ID, exe), 0o644); err != nil {
		return fmt.Errorf("autostart: %w", err)
	}
	return nil
}

func (a App) removeLaunchAgent() error {
	err := os.Remove(a.launchAgentPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// launchAgentPlist returns a LaunchAgent that runs exe once at login.
func launchAgentPlist(label, exe string) []byte {
	esc := func(s string) string {
		var b strings.Builder
		xml.EscapeText(&b, []byte(s))
		return b.String()
	}
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + esc(label) + `</string>
	<key>ProgramArguments</key>
	<array>
		<string>` + esc(exe) + `</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>ProcessType</key>
	<string>Interactive</string>
</dict>
</plist>
`)
}
