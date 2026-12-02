package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"fmt"
)

// ErrV20: Chrome 127+ usa app-bound encryption (prefixo "v20"), com chave
// diferente e derivada de DPAPI+app-bound — não suportado.
// v20 NÃO é tratado no voidx.py (que só checa v10/v11); replicado aqui.
var ErrV20 = errors.New("chromium v20 (app-bound) não suportado")

// DecryptChromium espelha D3kryptV4lU3 do voidx.py:
//
//	blob[0:3]  = prefixo ("v10"/"v11")
//	blob[3:15] = nonce (12 bytes)
//	blob[15:]  = ciphertext + tag GCM (16 bytes)
//
// Diferença conhecida vs. Python: o Python usa AES-GCM em modo decrypt puro e
// corta os últimos 16 bytes (não verifica a tag). Aqui usamos gcm.Open, que
// verifica a tag — logo dados corrompidos retornam erro em vez de lixo.
func DecryptChromium(key, blob []byte) ([]byte, error) {
	if len(blob) < 3+12+16 {
		return nil, errors.New("crypto: blob curto demais")
	}

	nonce := blob[3:15]
	ct := blob[15:]

	switch prefix := string(blob[:3]); prefix {
	case "v10", "v11":
		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}
		gcm, err := cipher.NewGCM(block)
		if err != nil {
			return nil, err
		}
		plain, err := gcm.Open(nil, nonce, ct, nil)
		if err != nil {
			return nil, err
		}
		return plain, nil
	case "v20":
		return nil, ErrV20
	default:
		return nil, fmt.Errorf("crypto: prefixo desconhecido %q", prefix)
	}
}
