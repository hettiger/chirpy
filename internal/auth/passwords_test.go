package auth_test

import (
	"testing"

	"github.com/hettiger/chirpy/internal/auth"
)

func TestCheckPasswordHash(t *testing.T) {
	tests := []struct {
		name            string
		checkedPassword string
		hashedPassword  string
		want            bool
		wantErr         bool
	}{
		{"empty match", "", "", true, false},
		{"empty mismatch", "", "mismatch", false, false},
		{"password match", "password", "password", true, false},
		{"password mismatch", "password", "mismatch", false, false},
		{"numeric match", "1234567890", "1234567890", true, false},
		{"numeric mismatch", "1234567890", "mismatch", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash, err := auth.HashPassword(tt.hashedPassword)
			if err != nil {
				t.Errorf("HashPassword() failed: %v", err)
			}

			got, gotErr := auth.CheckPasswordHash(tt.checkedPassword, hash)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("CheckPasswordHash() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("CheckPasswordHash() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("CheckPasswordHash() = %v, want %v", got, tt.want)
			}
		})
	}
}
