package detector

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"testing"
)

func TestVerifySignature_HS256(t *testing.T) {
	s := NewJWTSecurityScanner()

	message := "header.payload"
	secret := "secret"

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(message))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	if !s.verifySignature(message, signature, secret, "HS256") {
		t.Fatal("expected signature to be valid")
	}
	if s.verifySignature(message, signature, "wrong-secret", "HS256") {
		t.Fatal("expected signature validation to fail with wrong secret")
	}
}
