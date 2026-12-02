package system

import "os/exec"

// Kill replica `taskkill /im <name> /t /f` dos Z1pTh1ngs/ZipTelegram do voidx.py.
// Erros são ignorados (processo inexistente é esperado).
func Kill(names ...string) {
	for _, name := range names {
		// #nosec G204 — nomes vêm de constantes de processo fixas do voidx.py.
		_ = exec.Command("taskkill", "/im", name, "/t", "/f").Run()
	}
}
