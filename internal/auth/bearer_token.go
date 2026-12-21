package auth

import (
	"errors"
	"net/http"
	"regexp"
)

var (
	ErrMissingAuthorizationHeader = errors.New("missing authorization header")
	ErrMissingBearerToken         = errors.New("missing bearer token")

	regexpBearerToken = regexp.MustCompile(`(?i)^Bearer (\S+)$`)
)

func GetBearerToken(headers http.Header) (string, error) {
	authorization := headers.Get("Authorization")

	if authorization == "" {
		return "", ErrMissingAuthorizationHeader
	}

	matches := regexpBearerToken.FindStringSubmatch(authorization)

	if matches == nil {
		return "", ErrMissingBearerToken
	}

	return matches[1], nil
}
