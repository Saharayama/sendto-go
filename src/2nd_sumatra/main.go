package main

import (
	"os"
	"os/exec"
)

func main() {
	exePath := `C:\Program Files\SumatraPDF\SumatraPDF.exe`
	args := append([]string{"-new-window"}, os.Args[1:]...)
	cmd := exec.Command(exePath, args...)
	if err := cmd.Start(); err != nil {
		panic(err)
	}
}
