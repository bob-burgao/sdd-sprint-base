package common

import "regexp"

// EmailRegex é a validação de formato de e-mail compartilhada entre módulos
// que cadastram e-mail (ex: usuários, convites).
var EmailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// IsValidEmail reporta se email casa com EmailRegex.
func IsValidEmail(email string) bool {
	return EmailRegex.MatchString(email)
}
