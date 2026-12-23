package auth

import (
	"errors"
	"net/http"
)

var (
	ErrMissingAuthorizationHeader = errors.New("missing authorization header")
)

func GetAuthorizationHeader(headers http.Header) (string, error) {
	authorization := headers.Get("Authorization")

	if authorization == "" {
		return "", ErrMissingAuthorizationHeader
	}

	return authorization, nil
}
