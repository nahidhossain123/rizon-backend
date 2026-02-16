package utils

import (
	"strings"
)

func GenerateUsername(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) == 0 || parts[0] == "" {
		return "User"
	}
	return parts[0]
}
