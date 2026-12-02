package browser

import (
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
)

// levelDBLines replica o miolo de getT0k3n/G3tD1sc0rd do voidx.py:
// lista dir e, para cada arquivo terminado em ".log" ou ".ldb", devolve as
// linhas não vazias já com TrimSpace. Erros de leitura são ignorados (o Python
// abre com errors="ignore").
func levelDBLines(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var lines []string
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".log") && !strings.HasSuffix(name, ".ldb") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		for _, l := range strings.Split(string(data), "\n") {
			if s := strings.TrimSpace(l); s != "" {
				lines = append(lines, s)
			}
		}
	}
	return lines
}

// copyFile replica shutil.copy2(src, dst) para o essencial (conteúdo).
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

// randomTempDB replica temp + "cr" + 8 letras aleatórias + ".db" do voidx.py.
func randomTempDB() string {
	const letters = "bcdefghijklmnopqrstuvwxyz"
	var b [8]byte
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return filepath.Join(os.TempDir(), "cr"+string(b[:])+".db")
}
