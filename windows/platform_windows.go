package main

import (
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

var messageBox = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")

// fail ukáže okno s chybou (program nemá konzoli) a skončí.
func fail(msg string) {
	title, _ := syscall.UTF16PtrFromString("Moje peníze")
	text, _ := syscall.UTF16PtrFromString(msg)
	const mbOK, mbIconWarning = 0x0, 0x30
	messageBox.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), mbOK|mbIconWarning)
	os.Exit(1)
}

// info ukáže okno se zprávou a počká na OK.
func info(msg string) {
	title, _ := syscall.UTF16PtrFromString("Moje peníze")
	text, _ := syscall.UTF16PtrFromString(msg)
	const mbOK, mbIconInformation = 0x0, 0x40
	messageBox.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), mbOK|mbIconInformation)
}

func startDetached(exe, dir string) error {
	cmd := exec.Command(exe)
	cmd.Dir = dir
	return cmd.Start()
}

func openBrowser(url string) {
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Start()
}
