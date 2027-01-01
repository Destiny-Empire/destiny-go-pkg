package authverify

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func signIssuer(t *testing.T, key *rsa.PrivateKey, iss string) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, Claims{UserID: "u1", RegisteredClaims: jwt.RegisteredClaims{
		Issuer: iss, ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}})
	tok.Header["kid"] = "k1"
	s, err := tok.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Refresh token ký cùng khoá, cùng claims: không được dùng như access token.
func TestRefreshTokenIsNotAnAccessToken(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	srv := fakeJWKS(t, "k1", &key.PublicKey, nil)
	defer srv.Close()
	v := New(srv.URL).WithoutRevocations()
	for _, iss := range []string{"refresh", ""} {
		if _, err := v.Verify(context.Background(), signIssuer(t, key, iss)); !errors.Is(err, ErrWrongIssuer) {
			t.Fatalf("iss=%q: err=%v", iss, err)
		}
	}
	if _, err := v.Verify(context.Background(), signIssuer(t, key, AccessIssuer)); err != nil {
		t.Fatal(err)
	}
}

// Identity chết quá CacheTTL: khoá cũ vẫn kiểm được token còn hạn.
func TestStaleKeysSurviveIdentityOutage(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	srv := fakeJWKS(t, "k1", &key.PublicKey, nil)
	v := New(srv.URL).WithoutRevocations()
	tok := signIssuer(t, key, AccessIssuer)
	if _, err := v.Verify(context.Background(), tok); err != nil {
		t.Fatal(err)
	}
	srv.Close()
	v.fetchedAt = time.Now().Add(-CacheTTL - time.Minute)
	if _, err := v.Verify(context.Background(), tok); err != nil {
		t.Fatalf("phải dùng khoá cũ: %v", err)
	}
}
