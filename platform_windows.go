//go:build windows

package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"syscall"
	"time"
	"unsafe"

	"github.com/atotto/clipboard"
)

const (
	// Windows Virtual-Key Codes
	VK_BACK    = 0x08
	VK_TAB     = 0x09
	VK_RETURN  = 0x0D
	VK_SHIFT   = 0x10
	VK_CONTROL = 0x11
	VK_MENU    = 0x12 // Alt
	VK_V       = 0x56

	// Platform-agnostic key constants mapped to Windows VKs
	KeyBack   = VK_BACK
	KeyTab    = VK_TAB
	KeyReturn = VK_RETURN

	// SendInput flags
	INPUT_KEYBOARD    = 1
	KEYEVENTF_KEYUP   = 0x0002
	KEYEVENTF_UNICODE = 0x0004

	IDI_APPLICATION = 32512
)

// ─── Windows Win32 API ───────────────────────────────────────

var (
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procAttachConsole    = kernel32.NewProc("AttachConsole")
	procAllocConsole     = kernel32.NewProc("AllocConsole")
	procCreateMutexW     = kernel32.NewProc("CreateMutexW")
	procCloseHandle      = kernel32.NewProc("CloseHandle")

	user32             = syscall.NewLazyDLL("user32.dll")
	sendInput          = user32.NewProc("SendInput")
	procVkKeyScanW     = user32.NewProc("VkKeyScanW")
	procMapVirtualKeyW = user32.NewProc("MapVirtualKeyW")

	shell32 = syscall.NewLazyDLL("shell32.dll")

	instanceMutex uintptr
)

// silentCmd creates an exec.Cmd with CREATE_NO_WINDOW so zero black console windows ever flash
func silentCmd(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	return cmd
}

// acquireSingleInstance ensures only one instance of AutoTyper runs at a time
func acquireSingleInstance() bool {
	mutexName, _ := syscall.UTF16PtrFromString("Local\\AutoTyper_Instance_8080")
	handle, _, err := procCreateMutexW.Call(0, 1, uintptr(unsafe.Pointer(mutexName)))
	if err.(syscall.Errno) == 183 { // ERROR_ALREADY_EXISTS = 183
		return false
	}
	instanceMutex = handle
	return true
}

func releaseSingleInstance() {
	if instanceMutex != 0 {
		procCloseHandle.Call(instanceMutex)
		instanceMutex = 0
	}
}

func cleanupStaleInstances() {
	_ = silentCmd("taskkill", "/F", "/IM", "cloudflared.exe").Run()
	_ = silentCmd("taskkill", "/F", "/IM", "server.exe").Run()
	time.Sleep(100 * time.Millisecond)
}

func initConsole() {
	for _, arg := range os.Args[1:] {
		if arg == "--console" || arg == "-c" {
			// Try attaching to parent console (e.g. if run from PowerShell/cmd)
			r, _, _ := procAttachConsole.Call(uintptr(^uintptr(0))) // ATTACH_PARENT_PROCESS = -1
			if r == 0 {
				procAllocConsole.Call()
			}
			isConsoleAttached = true
			break
		}
	}
}

func openBrowser(url string) {
	_ = silentCmd("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

// ─── Windows SendInput Structures ────────────────────────────

type keybdInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

// 40 bytes on 64-bit Windows
type input struct {
	inputType uint32
	_         [4]byte
	ki        keybdInput
	_         [8]byte
}

func sendWinInput(inputs []input) {
	if len(inputs) == 0 {
		return
	}
	sendInput.Call(
		uintptr(len(inputs)),
		uintptr(unsafe.Pointer(&inputs[0])),
		uintptr(unsafe.Sizeof(inputs[0])),
	)
}

func sendInputRaw(vk uint16, sc uint16, flags uint32) {
	inp := []input{
		{
			inputType: INPUT_KEYBOARD,
			ki: keybdInput{
				wVk:     vk,
				wScan:   sc,
				dwFlags: flags,
			},
		},
	}
	sendWinInput(inp)
}

// pressKey presses and releases a key with physical hardware scancodes and dwell time (15-35ms)
func pressKey(vk uint16) {
	scan, _, _ := procMapVirtualKeyW.Call(uintptr(vk), 0)
	sc := uint16(scan)

	sendInputRaw(vk, sc, 0)
	time.Sleep(time.Duration(15+rand.Intn(20)) * time.Millisecond)
	sendInputRaw(vk, sc, KEYEVENTF_KEYUP)
}

// writeRune sends a physical hardware keystroke (Virtual Key + Hardware Scancode + Shift)
// This ensures 100% compatibility with remote desktop software (Getscreen, AnyDesk, RDP)
// and canvas-based web apps (Google Docs). Falls back to Unicode only for exotic symbols/emojis.
func writeRune(r rune) {
	vks, _, _ := procVkKeyScanW.Call(uintptr(r))
	if int16(vks) == -1 {
		// Non-keyboard symbol or emoji: use Unicode packet
		sendUnicodeRune(r)
		return
	}

	vk := uint16(vks & 0xFF)
	shiftState := uint16((vks >> 8) & 0xFF)
	needsShift := (shiftState & 0x01) != 0
	needsCtrl := (shiftState & 0x02) != 0
	needsAlt := (shiftState & 0x04) != 0

	scan, _, _ := procMapVirtualKeyW.Call(uintptr(vk), 0)
	sc := uint16(scan)

	// Hold modifier keys down
	if needsShift {
		shiftScan, _, _ := procMapVirtualKeyW.Call(uintptr(VK_SHIFT), 0)
		sendInputRaw(VK_SHIFT, uint16(shiftScan), 0)
		time.Sleep(time.Duration(8+rand.Intn(10)) * time.Millisecond)
	}
	if needsCtrl {
		ctrlScan, _, _ := procMapVirtualKeyW.Call(uintptr(VK_CONTROL), 0)
		sendInputRaw(VK_CONTROL, uint16(ctrlScan), 0)
		time.Sleep(time.Duration(8+rand.Intn(10)) * time.Millisecond)
	}
	if needsAlt {
		altScan, _, _ := procMapVirtualKeyW.Call(uintptr(VK_MENU), 0)
		sendInputRaw(VK_MENU, uint16(altScan), 0)
		time.Sleep(time.Duration(8+rand.Intn(10)) * time.Millisecond)
	}

	// Press key down
	sendInputRaw(vk, sc, 0)

	// Realistic human finger dwell time (15-35ms)
	time.Sleep(time.Duration(15+rand.Intn(20)) * time.Millisecond)

	// Release key up
	sendInputRaw(vk, sc, KEYEVENTF_KEYUP)

	// Release modifiers in reverse order
	if needsAlt {
		altScan, _, _ := procMapVirtualKeyW.Call(uintptr(VK_MENU), 0)
		sendInputRaw(VK_MENU, uint16(altScan), KEYEVENTF_KEYUP)
	}
	if needsCtrl {
		ctrlScan, _, _ := procMapVirtualKeyW.Call(uintptr(VK_CONTROL), 0)
		sendInputRaw(VK_CONTROL, uint16(ctrlScan), KEYEVENTF_KEYUP)
	}
	if needsShift {
		shiftScan, _, _ := procMapVirtualKeyW.Call(uintptr(VK_SHIFT), 0)
		sendInputRaw(VK_SHIFT, uint16(shiftScan), KEYEVENTF_KEYUP)
	}
}

func sendUnicodeRune(r rune) {
	down := []input{
		{
			inputType: INPUT_KEYBOARD,
			ki: keybdInput{
				wScan:   uint16(r),
				dwFlags: KEYEVENTF_UNICODE,
			},
		},
	}
	sendWinInput(down)

	time.Sleep(time.Duration(15+rand.Intn(20)) * time.Millisecond)

	up := []input{
		{
			inputType: INPUT_KEYBOARD,
			ki: keybdInput{
				wScan:   uint16(r),
				dwFlags: KEYEVENTF_UNICODE | KEYEVENTF_KEYUP,
			},
		},
	}
	sendWinInput(up)
}

func pasteClipboard(text string) error {
	if err := clipboard.WriteAll(text); err != nil {
		return err
	}
	time.Sleep(30 * time.Millisecond)

	ctrlScan, _, _ := procMapVirtualKeyW.Call(uintptr(VK_CONTROL), 0)
	vScan, _, _ := procMapVirtualKeyW.Call(uintptr(VK_V), 0)

	// Send Ctrl + V with natural delay and hardware scancodes
	down := []input{
		{inputType: INPUT_KEYBOARD, ki: keybdInput{wVk: VK_CONTROL, wScan: uint16(ctrlScan), dwFlags: 0}},
		{inputType: INPUT_KEYBOARD, ki: keybdInput{wVk: VK_V, wScan: uint16(vScan), dwFlags: 0}},
	}
	sendWinInput(down)
	time.Sleep(25 * time.Millisecond)
	up := []input{
		{inputType: INPUT_KEYBOARD, ki: keybdInput{wVk: VK_V, wScan: uint16(vScan), dwFlags: KEYEVENTF_KEYUP}},
		{inputType: INPUT_KEYBOARD, ki: keybdInput{wVk: VK_CONTROL, wScan: uint16(ctrlScan), dwFlags: KEYEVENTF_KEYUP}},
	}
	sendWinInput(up)
	return nil
}

// checkMouseFailsafe returns true if mouse cursor is slammed into the top-left corner (0,0)
func checkMouseFailsafe() bool {
	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt.X == 0 && pt.Y == 0
}

func formatHotkey(action string) string {
	return fmt.Sprintf("Win32 (%s)", action)
}
