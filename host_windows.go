package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func hide(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
func launch(url string) {
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		for _, p := range []string{"Microsoft/Edge/Application/msedge.exe", "Google/Chrome/Application/chrome.exe"} {
			f := filepath.Join(os.Getenv(env), p)
			if filepath.IsAbs(f) && exists(f) && exec.Command(f, "--app="+url, "--window-size=1020,740").Start() == nil {
				return
			}
		}
	}
	exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
}

// An exclusive file handle prevents two v2 launchers sharing the same virtual card.
func guard() {
	name, _ := syscall.UTF16PtrFromString(".X3-session")
	_, err := syscall.CreateFile(name, syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_HIDDEN, 0)
	if err != nil {
		msg, _ := syscall.UTF16PtrFromString("X3 is already open or this folder is read-only. Use Exit app or wait 150 seconds after closing the window. Extract to a writable folder.")
		title, _ := syscall.UTF16PtrFromString("Xteink X3 Firmware Emulator")
		syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 48)
		os.Exit(1)
	}
}
