//go:build windows

// FILE: internal/system/hwid_windows.go
package system

import (
	"context"
	"os/exec"
	"strings"
	"syscall"
)

// hwid replica `wmic csproduct get uuid` + `.split('\n')[1].strip()`
// (voidx.py L57-58). HideWindow evita o flash de console — o Python usa
// shell=True, que também oculta o console na prática.
func hwid(ctx context.Context) string {
	cmd := exec.CommandContext(ctx, "cmd", "/C", "wmic csproduct get uuid")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	lines := strings.Split(string(out), "\n")
	if len(lines) < 2 {
		return ""
	}
	return strings.TrimSpace(lines[1])
}
