package auth

import (
	"crypto/rand"
	"encoding/hex"
)

const refreshTokenBytes = 32

func MakeRefreshToken() string {
	randomBytes := make([]byte, refreshTokenBytes)
	_, err := rand.Read(randomBytes)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(randomBytes)
}
