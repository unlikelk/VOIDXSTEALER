//go:build !windows

// FILE: internal/system/hwid_other.go
package system

import "context"

// hwid não existe fora do Windows (wmic é específico do Windows). Stub para
// permitir o build cruzado em Linux. SysProcAttr.HideWindow é Windows-only,
// por isso a implementação real vive em hwid_windows.go.
func hwid(ctx context.Context) string { return "" }
