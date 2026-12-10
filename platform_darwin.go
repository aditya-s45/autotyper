//go:build darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/atotto/clipboard"
)

const (
	// macOS Virtual Key Codes
	KeyBack   uint16 = 51 // Delete / Backspace
	KeyTab    uint16 = 48 // Tab
	KeyReturn uint16 = 36 // Return
)

var lockFile *os.File

func silentCmd(name string, args ...string) *exec.Cmd {
	return exec.Command(name, args...)
}

func acquireSingleInstance() bool {
	lockPath := filepath.Join(os.TempDir(), "autotyper.lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return true // best-effort if temp dir is restricted
	}
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err != nil {
		f.Close()
		return false
	}
	lockFile = f
	return true
}

func releaseSingleInstance() {
	if lockFile != nil {
		_ = syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)
		_ = lockFile.Close()
		lockFile = nil
	}
}

func cleanupStaleInstances() {
	_ = exec.Command("pkill", "-x", "cloudflared").Run()
	time.Sleep(100 * time.Millisecond)
}

func initConsole() {
	isConsoleAttached = true
}

func openBrowser(url string) {
	_ = exec.Command("open", url).Start()
}

func pressKey(vk uint16) {
	script := fmt.Sprintf(`tell application "System Events" to key code %d`, vk)
	_ = exec.Command("osascript", "-e", script).Run()
}

func writeRune(r rune) {
	switch r {
	case '\n':
		pressKey(KeyReturn)
		return
	case '\t':
		pressKey(KeyTab)
		return
	case '\b':
		pressKey(KeyBack)
		return
	}

	s := string(r)
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	script := fmt.Sprintf(`tell application "System Events" to keystroke "%s"`, s)
	_ = exec.Command("osascript", "-e", script).Run()
}

func pasteClipboard(text string) error {
	if err := clipboard.WriteAll(text); err != nil {
		return err
	}
	time.Sleep(50 * time.Millisecond)
	return exec.Command("osascript", "-e", `tell application "System Events" to keystroke "v" using command down`).Run()
}

func checkMouseFailsafe() bool {
	return false
}
