package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	localAppData := os.Getenv("LOCALAPPDATA")
	exePath := filepath.Join(localAppData, `Microsoft\WindowsApps\mspaint.exe`)

	args := os.Args[1:]
	if len(args) == 0 {
		cmd := exec.Command(exePath)
		if err := cmd.Start(); err != nil {
			panic(err)
		}
		return
	}

	for _, arg := range args {
		cmd := exec.Command(exePath, arg)
		if err := cmd.Start(); err != nil {
			panic(err)
		}
	}
}
