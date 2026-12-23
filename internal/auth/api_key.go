package auth

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"regexp"
)

var (
	ErrMissingAPIKey = errors.New("missing API key")

	regexpAPIKey = regexp.MustCompile(`(?i)^ApiKey (\S+)$`)
)

func GetAPIKey(headers http.Header) (string, error) {
	authorization, err := GetAuthorizationHeader(headers)
	if err != nil {
		return "", err
	}

	matches := regexpAPIKey.FindStringSubmatch(authorization)

	if matches == nil {
		return "", ErrMissingAPIKey
	}

	return matches[1], nil
}

func CheckAPIKey(inputKey, secretKey string) bool {
	if secretKey == "" {
		return false
	}

	return subtle.ConstantTimeCompare([]byte(inputKey), []byte(secretKey)) == 1
}
