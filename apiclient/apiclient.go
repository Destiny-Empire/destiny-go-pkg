// Package apiclient — xác thực khoá API theo account cho service mở ra Internet.
//
// Service hỏi Identity khoá này của ai và có quyền gì, giữ kết quả 30 giây. Vì vậy tạo lại
// khoá, khoá account hay hạ quyền có hiệu lực trong tối đa 30 giây. Identity không trả lời thì
// dùng tiếp kết quả ĐÚNG gần nhất tối đa 10 phút; câu trả lời 401 luôn được áp ngay.
//
// KHÔNG log khoá. Cache chỉ giữ SHA-256 của khoá.
package apiclient

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	// ErrUnauthorized — khoá sai, đã tạo lại, hoặc account bị khoá (không phân biệt).
	ErrUnauthorized = errors.New("apiclient: khoá không hợp lệ")
	// ErrUnavailable — không hỏi được Identity và không có kết quả cũ đủ mới.
	ErrUnavailable = errors.New("apiclient: không xác thực được lúc này")
)

var keyRe = regexp.MustCompile(`^hub_[0-9a-f]{64}$`)

const (
	maxIPs     = 20
	maxBatch   = 500
	maxPending = 20000 // trần số nhóm chờ gửi khi Identity chết lâu
)

// Account — chủ khoá và quyền hiện tại.
type Account struct {
	UID         string   `json:"uid"`
	Username    string   `json:"username"`
	Permissions []string `json:"permissions"`
	// RatePerMin — số lượt mỗi phút đặt riêng cho khoá này (0 = không giới hạn); nil = chưa đặt,
	// service dùng mức mặc định của nó. Allow không đọc trường này.
	RatePerMin *int `json:"rate_per_min"`
}

// Can — account có quyền p không.
func (a *Account) Can(p string) bool {
	for _, x := range a.Permissions {
		if x == p {
			return true
		}
	}
	return false
}

// Config — IdentityURL, VerifyKey, Service bắt buộc; còn lại có mặc định.
type Config struct {
	IdentityURL string
	VerifyKey   string
	Service     string // tên service trong số liệu, vd. "mail"
	HTTP        *http.Client
	CacheTTL    time.Duration // 30s
	StaleTTL    time.Duration // 10 phút
	RatePerMin  int           // 120 lượt/phút mỗi account
	MaxEntries  int           // 2000 mục mỗi loại (đúng / sai)
	FlushEvery  time.Duration // 60s
	Now         func() time.Time
}

type hash = [sha256.Size]byte

type entry struct {
	acc *Account
	at  time.Time
}

type flight struct {
	done chan struct{}
	acc  *Account
	err  error
}

type usageKey struct{ uid, day, group, result string }

type usageVal struct {
	count int64
	ips   []string
}

type window struct {
	start time.Time
	n     int
}

// Client dùng chung cho cả process.
type Client struct {
	cfg Config

	mu       sync.Mutex
	good     map[hash]entry
	bad      map[hash]time.Time
	inflight map[hash]*flight
	rate     map[string]*window

	usageMu sync.Mutex
	usage   map[usageKey]*usageVal
}

// New kiểm cấu hình và dựng Client.
func New(cfg Config) (*Client, error) {
	cfg.IdentityURL = strings.TrimRight(strings.TrimSpace(cfg.IdentityURL), "/")
	if cfg.IdentityURL == "" || strings.TrimSpace(cfg.VerifyKey) == "" || cfg.Service == "" {
		return nil, errors.New("apiclient: cần IdentityURL, VerifyKey và Service")
	}
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: 5 * time.Second}
	}
	if cfg.CacheTTL <= 0 {
		cfg.CacheTTL = 30 * time.Second
	}
	if cfg.StaleTTL <= 0 {
		cfg.StaleTTL = 10 * time.Minute
	}
	if cfg.RatePerMin <= 0 {
		cfg.RatePerMin = 120
	}
	if cfg.MaxEntries <= 0 {
		cfg.MaxEntries = 2000
	}
	if cfg.FlushEvery <= 0 {
		cfg.FlushEvery = time.Minute
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Client{cfg: cfg, good: map[hash]entry{}, bad: map[hash]time.Time{}, inflight: map[hash]*flight{},
		rate: map[string]*window{}, usage: map[usageKey]*usageVal{}}, nil
}

// BearerKey lấy khoá từ `Authorization: Bearer`. Không bao giờ đọc query.
func BearerKey(r *http.Request) string {
	scheme, rest, ok := strings.Cut(strings.TrimSpace(r.Header.Get("Authorization")), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(rest)
}

// Verify trả chủ khoá, ErrUnauthorized hoặc ErrUnavailable.
func (c *Client) Verify(ctx context.Context, key string) (*Account, error) {
	if !keyRe.MatchString(key) {
		return nil, ErrUnauthorized
	}
	h := sha256.Sum256([]byte(key))
	now := c.cfg.Now()

	c.mu.Lock()
	if e, ok := c.good[h]; ok && now.Sub(e.at) < c.cfg.CacheTTL {
		c.mu.Unlock()
		return e.acc, nil
	}
	if at, ok := c.bad[h]; ok && now.Sub(at) < c.cfg.CacheTTL {
		c.mu.Unlock()
		return nil, ErrUnauthorized
	}
	if f, ok := c.inflight[h]; ok {
		c.mu.Unlock()
		select {
		case <-f.done:
			return f.acc, f.err
		case <-ctx.Done():
			return nil, ErrUnavailable
		}
	}
	f := &flight{done: make(chan struct{})}
	c.inflight[h] = f
	c.mu.Unlock()

	// Không theo ctx của caller: lượt hỏi này còn phục vụ các caller đang chờ chung.
	acc, err := c.ask(context.WithoutCancel(ctx), key)

	c.mu.Lock()
	switch {
	case err == nil:
		delete(c.bad, h)
		evict(c.good, h, c.cfg.MaxEntries, func(e entry) time.Time { return e.at })
		c.good[h] = entry{acc, now}
	case errors.Is(err, ErrUnauthorized):
		delete(c.good, h)
		evict(c.bad, h, c.cfg.MaxEntries, func(t time.Time) time.Time { return t })
		c.bad[h] = now
	default:
		if e, ok := c.good[h]; ok && now.Sub(e.at) < c.cfg.StaleTTL {
			acc, err = e.acc, nil
		}
	}
	f.acc, f.err = acc, err
	delete(c.inflight, h)
	c.mu.Unlock()
	close(f.done)
	return acc, err
}

// evict bỏ mục cũ nhất khi map đầy và h là mục mới.
func evict[V any](m map[hash]V, h hash, limit int, at func(V) time.Time) {
	if _, ok := m[h]; ok || len(m) < limit {
		return
	}
	var oldest hash
	var when time.Time
	first := true
	for k, v := range m {
		if t := at(v); first || t.Before(when) {
			oldest, when, first = k, t, false
		}
	}
	delete(m, oldest)
}

func (c *Client) size() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.good) + len(c.bad)
}

func (c *Client) post(ctx context.Context, path string, body any) (int, []byte, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.IdentityURL+path, bytes.NewReader(b))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Verify-Key", c.cfg.VerifyKey)
	res, err := c.cfg.HTTP.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	out, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	return res.StatusCode, out, err
}

func (c *Client) ask(ctx context.Context, key string) (*Account, error) {
	status, body, err := c.post(ctx, "/v1/service/api-key/verify", map[string]string{"api_key": key})
	if err != nil {
		log.Printf("apiclient: không gọi được Identity")
		return nil, ErrUnavailable
	}
	if status == http.StatusUnauthorized {
		var e struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		// 401 BAD_SERVICE = khoá verify của chính service sai: lỗi cấu hình, không phải lỗi người gọi.
		if json.Unmarshal(body, &e) == nil && e.Error.Code == "UNAUTHORIZED" {
			return nil, ErrUnauthorized
		}
	}
	var a Account
	if status != http.StatusOK || json.Unmarshal(body, &a) != nil || a.UID == "" {
		log.Printf("apiclient: Identity trả lời không dùng được (status=%d)", status)
		return nil, ErrUnavailable
	}
	return &a, nil
}

// Allow — giới hạn tốc độ theo account, cửa sổ 1 phút. false ⇒ số giây nên chờ.
func (c *Client) Allow(uid string) (bool, int) {
	now := c.cfg.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	w := c.rate[uid]
	if w == nil || now.Sub(w.start) >= time.Minute {
		if len(c.rate) >= c.cfg.MaxEntries {
			for k, v := range c.rate {
				if now.Sub(v.start) >= time.Minute {
					delete(c.rate, k)
				}
			}
		}
		w = &window{start: now}
		c.rate[uid] = w
	}
	if w.n >= c.cfg.RatePerMin {
		return false, max(1, int((time.Minute-now.Sub(w.start)+time.Second-1)/time.Second))
	}
	w.n++
	return true, 0
}

// Record ghi nhận một lượt gọi; result: ok | denied | error.
func (c *Client) Record(uid, group, result, ip string) {
	k := usageKey{uid, c.cfg.Now().UTC().Format("2006-01-02"), group, result}
	c.usageMu.Lock()
	defer c.usageMu.Unlock()
	c.addLocked(k, 1, ip)
}

func (c *Client) addLocked(k usageKey, n int64, ips ...string) {
	v := c.usage[k]
	if v == nil {
		if len(c.usage) >= maxPending {
			return
		}
		v = &usageVal{}
		c.usage[k] = v
	}
	v.count += n
next:
	for _, ip := range ips {
		if ip == "" || len(v.ips) >= maxIPs {
			continue
		}
		for _, x := range v.ips {
			if x == ip {
				continue next
			}
		}
		v.ips = append(v.ips, ip)
	}
}

type usageItem struct {
	UID    string   `json:"uid"`
	Day    string   `json:"day"`
	Group  string   `json:"group"`
	Result string   `json:"result"`
	Count  int64    `json:"count"`
	IPs    []string `json:"ips"`
}

// Flush gửi số lượt đã gom; phần gửi lỗi gộp lại cho lần sau.
func (c *Client) Flush(ctx context.Context) error {
	c.usageMu.Lock()
	pending := c.usage
	c.usage = map[usageKey]*usageVal{}
	c.usageMu.Unlock()

	items := make([]usageItem, 0, len(pending))
	for k, v := range pending {
		items = append(items, usageItem{k.uid, k.day, k.group, k.result, v.count, append([]string{}, v.ips...)})
	}
	for len(items) > 0 {
		n := min(maxBatch, len(items))
		status, _, err := c.post(ctx, "/v1/service/api-key/usage", map[string]any{"service": c.cfg.Service, "items": items[:n]})
		if err != nil || status != http.StatusNoContent {
			c.usageMu.Lock()
			for _, it := range items {
				c.addLocked(usageKey{it.UID, it.Day, it.Group, it.Result}, it.Count, it.IPs...)
			}
			c.usageMu.Unlock()
			return fmt.Errorf("apiclient: gửi số liệu lỗi (status=%d)", status)
		}
		items = items[n:]
	}
	return nil
}

// Run gửi số liệu định kỳ tới khi ctx huỷ, rồi gửi lần cuối.
func (c *Client) Run(ctx context.Context) {
	t := time.NewTicker(c.cfg.FlushEvery)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			if err := c.Flush(ctx); err != nil {
				log.Printf("%v", err)
			}
		case <-ctx.Done():
			last, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			if err := c.Flush(last); err != nil {
				log.Printf("%v", err)
			}
			return
		}
	}
}
