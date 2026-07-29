package common

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

// GenerateOpaqueToken gera nBytes aleatórios (crypto/rand), retornando o valor
// opaco em hex (entregue ao cliente) e o SHA-256 desse valor, também em hex
// (persistido no lugar do valor bruto) — padrão para qualquer token de uso
// único entregue fora do JWT (reset de senha, convite, ativação de conta).
func GenerateOpaqueToken(nBytes int) (raw string, hash string, err error) {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = hex.EncodeToString(buf)
	sum := sha256.Sum256([]byte(raw))
	hash = hex.EncodeToString(sum[:])
	return raw, hash, nil
}
