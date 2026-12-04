//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

// Mimo Windows slouží program hlavně k vyzkoušení.
func fail(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}

func info(msg string) { fmt.Println(msg) }

func startDetached(exe, dir string) error {
	cmd := exec.Command(exe)
	cmd.Dir = dir
	return cmd.Start()
}

func openBrowser(url string) {
	fmt.Println("Moje peníze běží na", url)
	if os.Getenv("MOJE_PENIZE_NO_BROWSER") != "" {
		return
	}
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	exec.Command(name, url).Start()
}
