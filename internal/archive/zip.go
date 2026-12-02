package archive

import (
	"archive/zip"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Folder zipa roots em dst preservando a estrutura relativa (prefixada pelo
// nome-base de cada root). Entradas que retornam erro em WalkDir são ignoradas.
func Folder(dst string, roots ...string) error {
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	zw := zip.NewWriter(out)
	for _, root := range roots {
		base := filepath.Base(filepath.Clean(root))
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return nil
			}
			return addFile(zw, filepath.ToSlash(filepath.Join(base, rel)), path)
		})
	}
	return zw.Close()
}

// Files escreve map[nomeNoZip]caminhoNoDisco em dst, copiando em streaming.
func Files(dst string, sources map[string]string) error {
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	zw := zip.NewWriter(out)
	for name, path := range sources {
		if err := addFile(zw, name, path); err != nil {
			return err
		}
	}
	return zw.Close()
}

// Dir zipa as entradas de topo de src (subdiretórios recursivamente).
// Espelha `for file in os.listdir(pathC): zf.write(pathC + "/" + file)` dos
// ZipTelegram / Z1pTh1ngs do voidx.py. Nomes para os quais skip retorna true
// são ignorados (no Python: entradas contendo ".zip", "tdummy", "user_data",
// "webview").
func Dir(dst, src string, skip func(name string) bool) error {
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	zw := zip.NewWriter(out)
	for _, e := range entries {
		if skip != nil && skip(e.Name()) {
			continue
		}
		path := filepath.Join(src, e.Name())
		if e.IsDir() {
			_ = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return nil
				}
				rel, err := filepath.Rel(src, p)
				if err != nil {
					return nil
				}
				return addFile(zw, filepath.ToSlash(rel), p)
			})
			continue
		}
		if err := addFile(zw, e.Name(), path); err != nil {
			return err
		}
	}
	return zw.Close()
}

func addFile(zw *zip.Writer, name, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, f)
	return err
}
