//go:build !windows

package crypto

import "errors"

// Unprotect só existe no Windows (DPAPI). Stub para permitir o build cruzado em
// Linux; a implementação real vive em dpapi.go (build tag windows).
func Unprotect(blob []byte) ([]byte, error) {
	return nil, errors.New("dpapi: não suportado fora do Windows")
}
