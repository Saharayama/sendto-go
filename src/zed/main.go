package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	localAppData := os.Getenv("LOCALAPPDATA")
	exePath := filepath.Join(localAppData, `Programs\Zed\bin\Zed.exe`)
	args := append([]string{"-n"}, os.Args[1:]...)
	cmd := exec.Command(exePath, args...)
	if err := cmd.Start(); err != nil {
		panic(err)
	}
}
