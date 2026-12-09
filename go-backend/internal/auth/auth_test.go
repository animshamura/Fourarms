package auth

import (
	"strings"
	"testing"
	"time"
)

func TestPBKDF2KnownVector(t *testing.T) {
	// RFC 7914 section 11 test vector for PBKDF2-HMAC-SHA256: "passwd"/"salt", c=1, dkLen=64 (prefix check).
	got := pbkdf2([]byte("passwd"), []byte("salt"), 1, 64)
	want := "55ac046e56e3089fec1691c22544b605f94185216dde0465e68b9d57c20dacbc"
	if hexs := toHex(got); !strings.HasPrefix(hexs, want) {
		t.Fatalf("pbkdf2 mismatch: %s", hexs)
	}
}

func toHex(b []byte) string {
	const d = "0123456789abcdef"
	out := make([]byte, 0, len(b)*2)
	for _, x := range b {
		out = append(out, d[x>>4], d[x&15])
	}
	return string(out)
}

func TestPasswordRoundTrip(t *testing.T) {
	h, err := HashPassword("correct horse battery", 1000)
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword("correct horse battery", h) || VerifyPassword("wrong", h) {
		t.Fatal("verify behaved incorrectly")
	}
	if VerifyPassword("x", "garbage") || VerifyPassword("x", "pbkdf2-sha256$0$aa$bb") {
		t.Fatal("malformed hash verified")
	}
}

func TestTokenRules(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	now := time.Now()
	tok, _ := NewToken(secret, "u1", "o1", time.Minute, now)
	if c, err := ParseToken(secret, tok, now); err != nil || c.Sub != "u1" || c.Org != "o1" {
		t.Fatalf("valid token rejected: %v", err)
	}
	if _, err := ParseToken(secret, tok, now.Add(2*time.Minute)); err == nil {
		t.Fatal("expired token accepted")
	}
	if _, err := ParseToken([]byte("another-secret-another-secret-123"), tok, now); err == nil {
		t.Fatal("wrong secret accepted")
	}
	parts := strings.Split(tok, ".")
	none := b64.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`)) + "." + parts[1] + "."
	if _, err := ParseToken(secret, none, now); err == nil {
		t.Fatal("alg=none accepted")
	}
	if _, err := ParseToken(secret, parts[0]+"."+parts[1]+"x."+parts[2], now); err == nil {
		t.Fatal("tampered payload accepted")
	}
}
