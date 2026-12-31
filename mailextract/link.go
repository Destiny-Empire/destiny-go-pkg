package mailextract

import (
	"html"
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
	anchorRe = regexp.MustCompile(`(?i)<a` + space + `((?:[^>"']|"[^"]*"|'[^']*')*)>([\s\S]*?)</a>`)
	hrefRe   = regexp.MustCompile(`(?i)(?:^|` + space + `|["'])href` + space + `*=` + space + `*(?:"([^"]*)"|'([^']*)'|([^"'\s>]+))`)
	altRe    = regexp.MustCompile(`(?i)\b(?:alt|aria-label|title)` + space + `*=` + space + `*(?:"([^"]*)"|'([^']*)')`)
	bareRe   = regexp.MustCompile(`(?i)https?://[^` + space[1:len(space)-1] + `<>"']+`)
	webRe    = regexp.MustCompile(`(?i)^https?://[^/?#\s]`) // url.Parse refuses links browsers open
	punctRe  = regexp.MustCompile(`[.,;:!?)\]}]+$`)
	// Only entities closed by ";": in a URL "&copy=2" is a parameter, not a © sign.
	entityRe = regexp.MustCompile(`(?i)&(?:amp|quot|apos|lt|gt|#\d{1,7}|#x[0-9a-f]{1,6});`)

	resetWord  = regexp.MustCompile(`(?i)(?:reset|forgot|đặt[- ]lại|dat[- ]lai|khôi[- ]phục|khoi[- ]phuc|quên[- ]mật|quen[- ]mat)`)
	loginWord  = regexp.MustCompile(`(?i)(?:sign[- ]?in|log[- ]?in|magic|secure[- ]link|đăng[- ]nhập|dang[- ]nhap)`)
	verifyWord = regexp.MustCompile(`(?i)(?:verif|confirm|activat|authenticat|authoriz|\bauth\b|xác[- ]minh|xac[- ]minh|xác[- ]nhận|xac[- ]nhan|xác[- ]thực|xac[- ]thuc|kích[- ]hoạt|kich[- ]hoat)`)
	badWord    = regexp.MustCompile(`(?i)(?:unsubscribe|opt[- ]?out|list[- ]?manage|preferences|đăng[- ]ký[- ]nhận|(?:huỷ|hủy)[- ]đăng[- ]ký|huy[- ]dang[- ]ky)`)
	badLabel   = regexp.MustCompile(`(?i)\b(?:help|support|privacy|terms)\b`)
)

func kindOf(s string) string {
	switch {
	case resetWord.MatchString(s):
		return "reset"
	case loginWord.MatchString(s):
		return "login"
	case verifyWord.MatchString(s):
		return "verify"
	}
	return ""
}

// Links returns the sign-in/verification links of a message, best first: links whose label or
// surrounding text names the action come before those recognised by URL alone.
func Links(htmlBody, text string) []Link {
	htmlBody = clip(htmlBody, maxHTML)
	if strings.Trim(text, " \r\n\t") == "" {
		text = Text(htmlBody)
	}
	text = clip(text, maxText)

	type ranked struct {
		Link
		score int
	}
	var found []ranked
	add := func(raw, label, context string) {
		if len(raw) > maxURL || !webRe.MatchString(raw) {
			return
		}
		byContext, byURL := kindOf(context), kindOf(raw)
		// A tracker host such as *.list-manage.com must not hide a real "Sign in" button.
		if badWord.MatchString(context) || (byContext == "" && badWord.MatchString(raw)) {
			return
		}
		l := ranked{Link: Link{URL: raw, Kind: byContext, Label: label, Strong: byContext != ""}}
		if l.Strong {
			l.score = 2
		} else {
			l.Kind = byURL
		}
		if byURL != "" {
			l.score++
		}
		if l.score > 0 {
			found = append(found, l)
		}
	}

	for _, m := range anchorRe.FindAllStringSubmatch(htmlBody, maxCandidates) {
		h := hrefRe.FindStringSubmatch(m[1])
		if h == nil {
			continue
		}
		label := Text(m[2])
		if label == "" { // image button
			if a := altRe.FindStringSubmatch(m[2]); a != nil {
				label = oneLine(html.UnescapeString(a[1] + a[2]))
			}
		}
		if badLabel.MatchString(label) {
			continue
		}
		add(strings.TrimSpace(entityRe.ReplaceAllStringFunc(h[1]+h[2]+h[3], html.UnescapeString)), label, label)
	}
	for _, loc := range bareRe.FindAllStringIndex(text, maxCandidates) {
		before, after := around(text, loc[0], loc[1], linkContext, linkContext)
		add(punctRe.ReplaceAllString(text[loc[0]:loc[1]], ""), "", oneLine(before+" "+after))
	}

	sort.SliceStable(found, func(i, j int) bool { return found[i].score > found[j].score })
	out := make([]Link, len(found))
	for i, f := range found {
		out[i] = f.Link
	}
	return out
}
