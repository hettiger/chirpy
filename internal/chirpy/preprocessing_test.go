package chirpy

import "testing"

func Test_cleanProfanity(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"empty string", "", ""},
		{"no profanity", "Hello, World!", "Hello, World!"},
		{"punctuation makes a different word", "Hello, kerfuffle!", "Hello, kerfuffle!"},
		{"replaces word", "Hello, kerfuffle opinion!", "Hello, **** opinion!"},
		{"replaces words", "Hello, kerfuffle or sHaRbErT opinions!", "Hello, **** or **** opinions!"},
		{"case insensitive", "Hello, sHaRbErT opinion!", "Hello, **** opinion!"},
		{"spacing is preserved", "Hello,   sHaRbErT opinion!", "Hello,   **** opinion!"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cleanProfanity(tt.s)
			if got != tt.want {
				t.Errorf("cleanProfanity() = %v, want %v", got, tt.want)
			}
		})
	}
}
