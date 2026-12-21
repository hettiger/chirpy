package auth_test

import (
	"testing"

	"github.com/hettiger/chirpy/internal/auth"
)

func TestCheckPasswordHash(t *testing.T) {
	tests := []struct {
		name            string
		checkedPassword string
		hashedPassword  *string
		want            bool
		wantErr         bool
	}{
		{"empty match", "", new(""), true, false},
		{"empty mismatch", "", new("mismatch"), false, false},
		{"password match", "password", new("password"), true, false},
		{"password mismatch", "password", new("mismatch"), false, false},
		{"numeric match", "1234567890", new("1234567890"), true, false},
		{"numeric mismatch", "1234567890", new("mismatch"), false, false},
		{"unset", "password", nil, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash := "unset"
			if tt.hashedPassword != nil {
				h, err := auth.HashPassword(*tt.hashedPassword)
				if err != nil {
					t.Fatalf("HashPassword() failed: %v", err)
				}
				hash = h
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
