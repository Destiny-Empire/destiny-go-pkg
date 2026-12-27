package apiclient

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

const goodKey = "hub_" + "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

var otherKey = strings.Replace(goodKey, "0", "f", 1)

type fake struct {
	mu     sync.Mutex
	status int // trả cho verify
	calls  int
	usage  []map[string]any
	uStat  int
	now    time.Time
	srv    *httptest.Server
	c      *Client
}

func newFake(t *testing.T, mut ...func(*Config)) *fake {
	f := &fake{status: 200, uStat: 204, now: time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC)}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Header.Get("X-Verify-Key") != "vk" {
			w.WriteHeader(401)
			_, _ = w.Write([]byte(`{"error":{"code":"BAD_SERVICE"}}`))
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if strings.HasSuffix(r.URL.Path, "/usage") {
			if f.uStat == 204 {
				f.usage = append(f.usage, body)
			}
			w.WriteHeader(f.uStat)
			return
		}
		f.calls++
		w.WriteHeader(f.status)
		if f.status == 200 {
			_, _ = w.Write([]byte(`{"uid":"u1","username":"ngan","permissions":["mail.checker.run"]}`))
		} else if f.status == 401 {
			_, _ = w.Write([]byte(`{"error":{"code":"UNAUTHORIZED"}}`))
		}
	}))
	t.Cleanup(f.srv.Close)
	cfg := Config{IdentityURL: f.srv.URL, VerifyKey: "vk", Service: "mail", RatePerMin: 3, Now: func() time.Time { f.mu.Lock(); defer f.mu.Unlock(); return f.now }}
	for _, m := range mut {
		m(&cfg)
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	f.c = c
	return f
}

func (f *fake) set(status int, advance time.Duration) {
	f.mu.Lock()
	f.status, f.now = status, f.now.Add(advance)
	f.mu.Unlock()
}
func (f *fake) count() int { f.mu.Lock(); defer f.mu.Unlock(); return f.calls }

func TestVerifyAndCache(t *testing.T) {
	f := newFake(t)
	a, err := f.c.Verify(context.Background(), goodKey)
	if err != nil || a.UID != "u1" || a.Username != "ngan" || !a.Can("mail.checker.run") || a.Can("mail.inbox.delete") {
		t.Fatalf("%+v %v", a, err)
	}
	_, _ = f.c.Verify(context.Background(), goodKey)
	if f.count() != 1 {
		t.Fatalf("30 giây đầu phải dùng cache: %d", f.count())
	}
	// Tạo lại khoá / khoá account: có hiệu lực ngay ở lần hỏi sau 30 giây, không dùng bản cũ.
	f.set(401, 31*time.Second)
	if _, err := f.c.Verify(context.Background(), goodKey); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("phải 401: %v", err)
	}
	f.set(500, 31*time.Second)
	if _, err := f.c.Verify(context.Background(), goodKey); err == nil {
		t.Fatal("đã bị từ chối thì không được sống lại khi Identity lỗi")
	}
}

func TestStaleWhenIdentityDown(t *testing.T) {
	f := newFake(t)
	_, _ = f.c.Verify(context.Background(), goodKey)
	f.set(500, 9*time.Minute)
	if _, err := f.c.Verify(context.Background(), goodKey); err != nil {
		t.Fatalf("trong 10 phút dùng kết quả cũ: %v", err)
	}
	if _, err := f.c.Verify(context.Background(), otherKey); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("khoá chưa thấy phải unavailable: %v", err)
	}
	f.set(500, 2*time.Minute)
	if _, err := f.c.Verify(context.Background(), goodKey); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("quá 10 phút: %v", err)
	}
	f.set(200, 0)
	if _, err := f.c.Verify(context.Background(), goodKey); err != nil {
		t.Fatalf("Identity sống lại: %v", err)
	}
}

func TestWrongServiceKeyIsNotUserFault(t *testing.T) {
	f := newFake(t, func(c *Config) { c.VerifyKey = "sai" })
	if _, err := f.c.Verify(context.Background(), goodKey); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("khoá verify sai là lỗi cấu hình, không phải khoá người dùng sai: %v", err)
	}
}

func TestMalformedKeyNeverCallsNetwork(t *testing.T) {
	f := newFake(t)
	for _, k := range []string{"", "abc", "hub_123", goodKey + "0", strings.ToUpper(goodKey)} {
		if _, err := f.c.Verify(context.Background(), k); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("%q: %v", k, err)
		}
	}
	if f.count() != 0 {
		t.Fatalf("khoá sai dạng không được gọi mạng: %d", f.count())
	}
}

func TestConcurrentVerifySharesOneCall(t *testing.T) {
	f := newFake(t)
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = f.c.Verify(context.Background(), goodKey) }()
	}
	wg.Wait()
	if f.count() != 1 {
		t.Fatalf("20 lượt cùng lúc chỉ được hỏi 1 lần: %d", f.count())
	}
}

func TestCacheBounded(t *testing.T) {
	f := newFake(t, func(c *Config) { c.MaxEntries = 8 })
	_, _ = f.c.Verify(context.Background(), goodKey)
	f.set(401, 0)
	for i := range 40 {
		k := "hub_" + strings.Repeat("0", 60) + string("0123456789abcdef"[i%16]) + string("0123456789abcdef"[i/16]) + "ab"
		_, _ = f.c.Verify(context.Background(), k)
	}
	if n := f.c.size(); n > 16 {
		t.Fatalf("cache phải có trần: %d", n)
	}
	before := f.count()
	if _, err := f.c.Verify(context.Background(), goodKey); err != nil || f.count() != before {
		t.Fatalf("khoá rác không được đẩy khoá thật khỏi cache: %v", err)
	}
}

func TestRateLimit(t *testing.T) {
	f := newFake(t)
	for i := range 3 {
		if ok, _ := f.c.Allow("u1"); !ok {
			t.Fatalf("lượt %d phải qua", i)
		}
	}
	ok, retry := f.c.Allow("u1")
	if ok || retry < 1 || retry > 60 {
		t.Fatalf("lượt 4: %v %d", ok, retry)
	}
	if ok, _ := f.c.Allow("u2"); !ok {
		t.Fatal("account khác không bị ảnh hưởng")
	}
	f.set(200, 61*time.Second)
	if ok, _ := f.c.Allow("u1"); !ok {
		t.Fatal("hết phút phải qua")
	}
}

func TestUsageMergedAndRetried(t *testing.T) {
	f := newFake(t)
	f.c.Record("u1", "messages", "ok", "1.1.1.1")
	f.c.Record("u1", "messages", "ok", "1.1.1.1")
	f.uStat = 500
	if err := f.c.Flush(context.Background()); err == nil {
		t.Fatal("lỗi gửi phải báo")
	}
	f.c.Record("u1", "messages", "ok", "2.2.2.2")
	f.uStat = 204
	if err := f.c.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	items := f.usage[0]["items"].([]any)
	it := items[0].(map[string]any)
	if len(items) != 1 || it["count"] != 3.0 || len(it["ips"].([]any)) != 2 || it["day"] != "2026-12-27" || f.usage[0]["service"] != "mail" {
		t.Fatalf("gộp sai: %v", f.usage[0])
	}
	_ = f.c.Flush(context.Background())
	if len(f.usage) != 1 {
		t.Fatal("không có gì mới thì không gửi")
	}
}

func TestBearerKey(t *testing.T) {
	r := httptest.NewRequest("GET", "/?key="+goodKey+"&api_key="+goodKey, nil)
	if BearerKey(r) != "" {
		t.Fatal("không nhận khoá qua query")
	}
	r.Header.Set("Authorization", "bearer  "+goodKey+" ")
	if BearerKey(r) != goodKey {
		t.Fatal("Bearer không phân biệt hoa thường")
	}
	r.Header.Set("Authorization", "Basic "+goodKey)
	if BearerKey(r) != "" {
		t.Fatal("chỉ nhận Bearer")
	}
}

func TestConfigRequired(t *testing.T) {
	for _, c := range []Config{{VerifyKey: "a", Service: "m"}, {IdentityURL: "http://x", Service: "m"}, {IdentityURL: "http://x", VerifyKey: "a"}} {
		if _, err := New(c); err == nil {
			t.Fatalf("thiếu cấu hình phải lỗi: %+v", c)
		}
	}
}
