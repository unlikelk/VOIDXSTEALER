// Package obf guarda textos codificados em base64(XOR(texto, chave)) que sao
// decodificados apenas em tempo de execucao. A chave e os blobs sao regerados a
// cada build por scripts/gen_obf.py (o arquivo blobs_gen.go e gerado). Use os
// simbolos exportados deste pacote no lugar de literais.
package obf

import "encoding/base64"

// deob decodifica um blob base64 e aplica o XOR repetido de key.
func deob(blob string) string {
	raw, err := base64.StdEncoding.DecodeString(blob)
	if err != nil {
		return ""
	}
	for i := range raw {
		raw[i] ^= key[i%len(key)]
	}
	return string(raw)
}
