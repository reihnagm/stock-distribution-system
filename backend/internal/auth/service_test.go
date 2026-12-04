package auth

import "testing"

func TestHashTokenStable(t *testing.T) {
	a := hashToken("refresh-token-check")
	b := hashToken("refresh-token-check")
	if a == "" || a != b {
		t.Fatalf("hash token harus deterministic")
	}
	if a == "refresh-token-check" {
		t.Fatalf("refresh token tidak boleh disimpan plaintext")
	}
}

func TestRandomToken(t *testing.T) {
	a, err := randomToken()
	if err != nil {
		t.Fatal(err)
	}
	b, err := randomToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) < 32 || a == b {
		t.Fatalf("random refresh token tidak valid")
	}
}
