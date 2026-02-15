package utils

import (
	"strconv"
	"strings"
	"time"
)

func GenerateUsername(email string) string {
	parts := strings.Split(email, "@")
	return parts[0] + strconv.Itoa(int(time.Now().Unix()))
}
