package auth_test

import (
	"net/http"
	"testing"

	"github.com/hettiger/chirpy/internal/auth"
)

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name    string
		headers http.Header
		want    string
		wantErr bool
	}{
		{"valid", http.Header{"Authorization": []string{"Bearer TOKEN_STRING"}}, "TOKEN_STRING", false},
		{"missing header", http.Header{}, "", true},
		{"weird whitespace", http.Header{"Authorization": []string{"  Bearer   TOKEN_STRING   "}}, "", true},
		{"missing token", http.Header{"Authorization": []string{"Bearer "}}, "", true},
		{"lowercase scheme", http.Header{"Authorization": []string{"bearer TOKEN_STRING"}}, "TOKEN_STRING", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := auth.GetBearerToken(tt.headers)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetBearerToken() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetBearerToken() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("GetBearerToken() = %v, want %v", got, tt.want)
			}
		})
	}
}
