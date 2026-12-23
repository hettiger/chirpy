package auth

import (
	"errors"
	"net/http"
	"regexp"
)

var (
	ErrMissingBearerToken = errors.New("missing bearer token")

	regexpBearerToken = regexp.MustCompile(`(?i)^Bearer (\S+)$`)
)

func GetBearerToken(headers http.Header) (string, error) {
	authorization, err := GetAuthorizationHeader(headers)
	if err != nil {
		return "", err
	}

	matches := regexpBearerToken.FindStringSubmatch(authorization)

	if matches == nil {
		return "", ErrMissingBearerToken
	}

	return matches[1], nil
}
