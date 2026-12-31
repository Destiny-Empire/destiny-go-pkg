// Package mailextract finds the one-time code and the sign-in/verification link in an email.
//
// It is the only implementation: services attach Detected to the messages they return and
// clients just display it. Codes and links are credentials: never log them, nor the message.
package mailextract

import (
	"html"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Detected is what a service attaches to a message.
type Detected struct {
	Code string `json:"code"` // "" when the message has none
	Link *Link  `json:"link,omitempty"`
}

// Message bodies are attacker controlled, so the amount of work per message is capped.
const (
	maxHTML       = 1 << 20
	maxText       = 256 << 10
	maxCandidates = 200
)

// Detect looks for a code and a link in one message. Any argument may be empty.
func Detect(subject, text, htmlBody string) Detected {
	d := Detected{Code: FindCode(0, subject, text, htmlBody)}
	if links := Links(htmlBody, text); len(links) > 0 {
		d.Link = &links[0]
	}
	return d
}

// space matches what a reader sees as white space. RE2's \s is ASCII only.
const space = `[\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]`

var (
	spaceRe   = regexp.MustCompile(space + `+`)
	commentRe = regexp.MustCompile(`<!--[\s\S]*?-->`)
	hiddenRe  = regexp.MustCompile(`(?i)<head\b[\s\S]*?</head>|<script\b[\s\S]*?</script>|<style\b[\s\S]*?</style>`)
	tagRe     = regexp.MustCompile(`<[^>]*>`)
)

// Text returns the visible text of an HTML body on one line, entities decoded.
func Text(htmlBody string) string {
	s := clip(htmlBody, maxHTML)
	s = commentRe.ReplaceAllString(s, " ")
	s = hiddenRe.ReplaceAllString(s, " ")
	return oneLine(html.UnescapeString(tagRe.ReplaceAllString(s, " ")))
}

func oneLine(s string) string { return strings.Trim(spaceRe.ReplaceAllString(s, " "), " ") }

// clip cuts s to at most n bytes without splitting a character.
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for i := 0; i < utf8.UTFMax && !utf8.RuneStart(s[n]); i++ {
		n--
	}
	return s[:n]
}

// around returns up to before/after characters on each side of s[from:to].
func around(s string, from, to, before, after int) (string, string) {
	start, end := from, to
	for i := 0; i < before && start > 0; i++ {
		_, n := utf8.DecodeLastRuneInString(s[:start])
		start -= n
	}
	for i := 0; i < after && end < len(s); i++ {
		_, n := utf8.DecodeRuneInString(s[end:])
		end += n
	}
	return s[start:from], s[to:end]
}
