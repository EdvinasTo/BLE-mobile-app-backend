package auth

import (
	"net/mail"
	"strings"
)

func validEmail(email string) bool {
	email = strings.TrimSpace(email)

	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
