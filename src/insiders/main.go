package main

import (
	"os"
	"os/exec"
)

func main() {
	exePath := `C:\Program Files\Microsoft VS Code Insiders\Code - Insiders.exe`
	args := append([]string{"-n"}, os.Args[1:]...)
	cmd := exec.Command(exePath, args...)
	if err := cmd.Start(); err != nil {
		panic(err)
	}
}
