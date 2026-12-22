package auth

import (
	"testing"
)

const (
	bitsPerByte = 8
	bitsPerHex  = 4
)

func TestMakeRefreshTokenYieldsExpectedLength(t *testing.T) {
	got := MakeRefreshToken()
	want := refreshTokenBytes * bitsPerByte / bitsPerHex

	if len(got) != want {
		t.Errorf("MakeRefreshToken() = %v (%d), want %v", got, len(got), want)
	}
}

func TestMakeRefreshTokenYieldsDistinctValues(t *testing.T) {
	gotA := MakeRefreshToken()
	gotB := MakeRefreshToken()

	if gotA == gotB {
		t.Errorf("Calling MakeRefreshToken() twice produced the same value: %s", gotA)
	}
}
