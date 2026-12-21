package auth_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hettiger/chirpy/internal/auth"
)

func TestValidateJWT(t *testing.T) {
	id, err := uuid.NewUUID()
	if err != nil {
		t.Fatalf("error creating fake id: %s", err)
	}

	tokenSecret := "fake-token-secret"

	token, err := auth.MakeJWT(id, tokenSecret, 5*time.Minute)
	if err != nil {
		t.Fatalf("error creating fake token: %s", err)
	}

	expiredToken, err := auth.MakeJWT(id, tokenSecret, -time.Hour)
	if err != nil {
		t.Fatalf("error creating fake token: %s", err)
	}

	tests := []struct {
		name        string
		tokenString string
		tokenSecret string
		want        uuid.UUID
		wantErr     bool
	}{
		{"valid token", token, tokenSecret, id, false},
		{"expired token", expiredToken, tokenSecret, uuid.UUID{}, true},
		{"invalid token", "invalid", tokenSecret, uuid.UUID{}, true},
		{"invalid token secret", token, "invalid", uuid.UUID{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := auth.ValidateJWT(tt.tokenString, tt.tokenSecret)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ValidateJWT() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ValidateJWT() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("ValidateJWT() = %s, want %s", got, tt.want)
			}
		})
	}
}
