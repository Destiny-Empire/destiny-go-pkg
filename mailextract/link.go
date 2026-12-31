package mailextract

import (
	"regexp"
	"sort"
	"strings"
)

// Link is a sign-in, verification or password-reset link. URL is a bearer credential, returned
// verbatim apart from HTML entity decoding. It is always http(s) with a host.
type Link struct {
	URL   string `json:"url"`
	Kind  string `json:"kind"`  // "login", "verify" or "reset"
	Label string `json:"label"` // button text, "" for a bare URL

	// Strong: the label or the surrounding text says what the link is, not just its URL.
	Strong bool `json:"-"`
}

const (
	maxURL      = 4096
	linkContext = 120
)

var (
	bareRe  = regexp.MustCompile(`(?i)https?://[^` + space[1:len(space)-1] + `<>"']+`)
	webRe   = regexp.MustCompile(`(?i)^https?://[^/?#\s]+`) // url.Parse refuses links browsers open
	punctRe = regexp.MustCompile(`[.,;:!?)\]}]+$`)
	utmRe   = regexp.MustCompile(`(?i)^\?(?:utm_[a-z]+=[^&#]*&?)*$`)
	tokenRe = regexp.MustCompile(`[A-Za-z0-9_.%-]{16,}`)

	kindWords = []struct {
		kind string
		re   wordSet // in labels and text, whole words
		url  *regexp.Regexp
	}{
		{"reset", wordList(`reset|resetting|forgot|(?:change|new|set|choose|create)(?: your| a| my)?(?: new)? password|(?:đặt|dat)[- ](?:lại|lai)|(?:khôi|khoi)[- ](?:phục|phuc)|(?:quên|quen)[- ](?:mật|mat)|(?:đổi|doi) (?:mật khẩu|mat khau)`),
			regexp.MustCompile(`(?i)(?:^|[^a-z])(?:reset|forgot|recover)`)},
		{"login", wordList(`sign[- ]?in|signing in|log[- ]?in|logging in|magic[- ]?link|secure[- ]link|(?:đăng|dang)[- ](?:nhập|nhap)`),
			regexp.MustCompile(`(?i)(?:^|[^a-z])(?:sign[-_]?in|log[-_]?in|magic)`)},
		{"verify", wordList(`verify|verifying|verification|confirm|confirming|confirmation|activate|activating|activation|authenticate|authentication|authori[sz]e|auth|(?:xác|xac)[- ](?:minh|nhận|nhan|thực|thuc)|(?:kích|kich)[- ](?:hoạt|hoat)`),
			regexp.MustCompile(`(?i)(?:^|[^a-z])(?:verif|confirm|activat|authenticat|authori[sz]|o?auth2?(?:[^a-z0-9]|$))`)},
	}

	// Words of links that do something else, whatever verb comes with them.
	badWord = wordList(`(?:learn|read|find out) more|tìm hiểu thêm|xem thêm|unsubscribe|opt[- ]?out|preferences|deactivate|cancel|lock|report|orders?|booking|delivery|didn['’]?t|did not|not you|wasn['’]?t|let us know|trouble|(?:login|log[- ]in|sign[- ]?in) (?:help|support|issues?|problems?)` +
		`|đăng ký nhận|(?:huỷ|hủy|huy)(?: (?:đăng ký|dang ky))?|đơn hàng|don hang|nhận (?:được )?hàng|không phải|khong phai`)
	badPath = regexp.MustCompile(`(?i)(?:^|[^a-z])(?:unsubscribe|opt[-_]?out|preferences|settings|cancel|deactivate|delete|orders?|received|booking)|/(?:blog|help|support|articles?|docs|faq|news|learn|legal|privacy|terms)(?:/|$)`)
	// Labels that only make sense with the sentence before them.
	hereWord = wordList(`(?:click |tap |press )?(?:here|this link|the link)|(?:(?:nhấn|bấm|nhấp|click) )?(?:vào |tại )?(?:đây|liên kết này|link này)`)
	badHost  = regexp.MustCompile(`(?i)list-?manage`)
	// A login page, as linked from the header of every newsletter, signs nobody in.
	loginPage = regexp.MustCompile(`(?i)^/(?:[a-z]{2}(?:-[a-z]{2})?/)?(?:(?:accounts?|users?|auth|app)/)?(?:log[-_]?in|sign[-_]?in|dang-?nhap)(?:\.[a-z]{3,4})?/?$`)
)

func kindOf(s string) string {
	for _, k := range kindWords {
		if hasWord(k.re, s) {
			return k.kind
		}
	}
	return ""
}

// nearestKind is the kind named closest to the end of s.
func nearestKind(s string) string {
	kind, at := "", -1
	for _, k := range kindWords {
		if w := words(k.re, s); len(w) > 0 && w[len(w)-1].to > at {
			kind, at = k.kind, w[len(w)-1].to
		}
	}
	return kind
}

func kindOfURL(s string) string {
	for _, k := range kindWords {
		if k.url.MatchString(s) {
			return k.kind
		}
	}
	return ""
}

// target returns where a URL seen in the visible text leads: the link showing it may cut it short.
func target(anchors []anchor, url string) string {
	href := url
	for _, a := range anchors {
		if a.label == url {
			return a.href
		}
		if href == url && strings.HasPrefix(a.label, url) {
			href = a.href
		}
	}
	return href
}

// Links returns the sign-in/verification links of a message, best first. Links that do what the
// subject announces win, then those whose label or surrounding text names the action, then those
// recognised by URL alone.
func Links(subject, htmlBody, text string) []Link {
	visibleText, anchors := parse(htmlBody)
	fromHTML := strings.TrimSpace(text) == ""
	if fromHTML {
		text = visibleText
	}
	text = clip(text, maxText)
	intent := kindOf(oneLine(clip(subject, maxSubject)))

	type ranked struct {
		Link
		score int
	}
	var found []ranked
	add := func(raw, label, kind string, score int) {
		host := webRe.FindString(raw)
		if host == "" || len(raw) > maxURL {
			return
		}
		rest := raw[len(host):]
		path, query := rest, ""
		if i := strings.IndexAny(rest, "?#"); i >= 0 {
			path, query = rest[:i], rest[i:]
		}
		plain := query == "" || utmRe.MatchString(query)
		if badPath.MatchString(path) || (plain && (strings.Trim(path, "/") == "" || loginPage.MatchString(path))) {
			return
		}
		l := ranked{Link: Link{URL: raw, Kind: kind, Label: label, Strong: kind != ""}, score: score}
		byURL := kindOfURL(raw)
		if !l.Strong {
			// A tracker host such as *.list-manage.com only hides links nothing else identifies.
			if byURL == "" || badHost.MatchString(host) {
				return
			}
			l.Kind, l.score = byURL, 0
		}
		if byURL != "" {
			l.score++
		}
		if tokenRe.MatchString(rest) {
			l.score++
		}
		if l.Kind != "login" { // "Sign in" is also in most headers
			l.score++
		}
		if l.Kind == intent {
			l.score += 3
		}
		found = append(found, l)
	}

	for _, a := range anchors {
		if hasWord(badWord, a.label) {
			continue
		}
		kind := kindOf(a.label)
		if kind == "" && hasWord(hereWord, a.label) {
			lead := a.lead
			if end := sentenceRe.FindAllStringIndex(lead, -1); end != nil {
				lead = lead[end[len(end)-1][1]:]
			}
			if hasWord(badWord, lead) {
				continue
			}
			kind = nearestKind(lead)
		}
		add(a.href, a.label, kind, 4)
	}
	urls := bareRe.FindAllStringIndex(text, maxCandidates)
	for i, m := range urls {
		// Only the words between this URL and its neighbours are about it.
		from, to := 0, len(text)
		if i > 0 {
			from = urls[i-1][1]
		}
		if i+1 < len(urls) {
			to = urls[i+1][0]
		}
		lead := oneLine(before(text[from:m[0]], m[0]-from, linkContext))
		if hasWord(badWord, lead) {
			continue
		}
		kind, score := nearestKind(lead), 4
		if kind == "" {
			trail := after(text[m[1]:to], 0, linkContext)
			if nl := strings.IndexByte(trail, '\n'); nl >= 0 {
				trail = trail[:nl]
			}
			if trail = oneLine(trail); !hasWord(badWord, trail) {
				kind, score = kindOf(trail), 3
			}
		}
		raw := strings.ReplaceAll(punctRe.ReplaceAllString(text[m[0]:m[1]], ""), "&amp;", "&")
		if fromHTML {
			raw = target(anchors, raw)
		}
		add(raw, "", kind, score)
	}

	sort.SliceStable(found, func(i, j int) bool { return found[i].score > found[j].score })
	out := make([]Link, len(found))
	for i, f := range found {
		out[i] = f.Link
	}
	return out
}
