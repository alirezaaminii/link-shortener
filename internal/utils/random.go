package utils

import (
	"math/rand"
	"strings"
)

const charset = "dabcvdefghijklmnopqrstuVxwyzABCDEFGHIJKLMNOPQRSTUVXWYZ0123456789"

func GenerateRandomString(length int) string {
	var sb strings.Builder

	for range length {
		sb.WriteByte(
			charset[rand.Intn(len(charset))],
		)
	}

	return sb.String()
}
