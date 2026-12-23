package auth_test

import (
	"net/http"
	"testing"

	"github.com/hettiger/chirpy/internal/auth"
)

func TestGetAPIKey(t *testing.T) {
	tests := []struct {
		name    string
		headers http.Header
		want    string
		wantErr bool
	}{
		{"valid", http.Header{"Authorization": []string{"ApiKey KEY_STRING"}}, "KEY_STRING", false},
		{"missing header", http.Header{}, "", true},
		{"weird whitespace", http.Header{"Authorization": []string{"  ApiKey   KEY_STRING   "}}, "", true},
		{"missing key", http.Header{"Authorization": []string{"ApiKey "}}, "", true},
		{"lowercase scheme", http.Header{"Authorization": []string{"apikey KEY_STRING"}}, "KEY_STRING", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := auth.GetAPIKey(tt.headers)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetAPIKey() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetAPIKey() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("GetAPIKey() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCheckAPIKey(t *testing.T) {
	tests := []struct {
		name      string
		inputKey  string
		secretKey string
		want      bool
	}{
		{"equal", "secret", "secret", true},
		{"not equal", "foo", "bar", false},
		{"empty key", "", "secret", false},
		{"empty secret", "secret", "", false},
		{"both empty", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := auth.CheckAPIKey(tt.inputKey, tt.secretKey)
			if got != tt.want {
				t.Errorf("CheckAPIKey() = %v, want %v", got, tt.want)
			}
		})
	}
}
