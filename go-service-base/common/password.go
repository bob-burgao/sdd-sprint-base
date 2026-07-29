package common

import "golang.org/x/crypto/bcrypt"

// HashPassword envolve bcrypt.GenerateFromPassword com bcrypt.DefaultCost —
// usar em qualquer módulo que precise persistir senha (ex: cadastro de
// usuário, troca de senha).
func HashPassword(plain string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// ComparePassword compara uma senha em texto puro com um hash bcrypt.
func ComparePassword(hashed, plain string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(plain))
}
