package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Một Identity giả: /v1/revocations lọc theo since như thật và đếm lượt gọi.
func fakeIdentity(t *testing.T, revokedAt time.Time, status int) (*httptest.Server, string, *atomic.Int32) {
	t.Helper()
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/revocations" {
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{map[string]string{
				"kty": "RSA", "kid": "k1", "n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
				"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
			}}})
			return
		}
		calls.Add(1)
		if r.Header.Get("X-Internal-Key") != "k" {
			t.Error("lượt gọi thu hồi thiếu X-Internal-Key")
		}
		if status != 200 {
			w.WriteHeader(status)
			return
		}
		since, _ := strconv.ParseInt(r.URL.Query().Get("since"), 10, 64)
		revs := []any{}
		if revokedAt.Unix() > since {
			revs = append(revs, map[string]string{"jti": "j1", "revoked_at": revokedAt.Format(time.RFC3339Nano)})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"now": time.Now().Unix(), "revocations": revs})
	}))
	t.Cleanup(srv.Close)
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, Claims{UserID: "u1", RegisteredClaims: jwt.RegisteredClaims{
		ID: "j1", Issuer: "identity", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}})
	tok.Header["kid"] = "k1"
	s, err := tok.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return srv, s, &calls
}

// Token thu hồi 8 phút trước khi client khởi động phải bị chặn.
func TestFreshClientSeesRecentRevocations(t *testing.T) {
	srv, tok, _ := fakeIdentity(t, time.Now().Add(-8*time.Minute), 200)
	if _, err := NewClient(srv.URL, "k").Verify(context.Background(), tok); err == nil {
		t.Fatal("token đã thu hồi vẫn qua")
	}
}

// Nhiều request đồng thời: một lượt gọi, không request nào lọt qua trước khi có danh sách.
func TestRevocationLoadIsSharedAndThrottled(t *testing.T) {
	srv, tok, calls := fakeIdentity(t, time.Now().Add(-time.Minute), 200)
	c := NewClient(srv.URL, "k")
	var wg sync.WaitGroup
	for range [20]int{} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.Verify(context.Background(), tok); err == nil {
				t.Error("token đã thu hồi vẫn qua")
			}
		}()
	}
	wg.Wait()
	if n := calls.Load(); n != 1 {
		t.Fatalf("gọi %d lần, muốn 1", n)
	}
}

// Identity lỗi: không fail verify và không gọi lại ở mỗi request.
func TestRevocationErrorBacksOff(t *testing.T) {
	srv, tok, calls := fakeIdentity(t, time.Time{}, 500)
	c := NewClient(srv.URL, "k")
	for range [10]int{} {
		if _, err := c.Verify(context.Background(), tok); err != nil {
			t.Fatal(err)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Fatalf("gọi %d lần, muốn 1", n)
	}
}
