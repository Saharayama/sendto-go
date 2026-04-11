package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

var appDataDirName = "SumatraPDF2"

func main() {
	exePath := `C:\Program Files\SumatraPDF\SumatraPDF.exe`
	localAppData := os.Getenv("LOCALAPPDATA")
	sumatraDir := filepath.Join(localAppData, appDataDirName)
	args := []string{"-new-window", "-appdata", sumatraDir}
	args = append(args, os.Args[1:]...)
	cmd := exec.Command(exePath, args...)
	if err := cmd.Start(); err != nil {
		panic(err)
	}
}
