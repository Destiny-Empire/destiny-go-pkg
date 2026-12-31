// Package mailextract finds the one-time code and the sign-in/verification link in an email.
//
// It is the only implementation: services attach Detected to the messages they return and
// clients just display it. Codes and links are credentials: never log them, nor the message.
//
// Message bodies are attacker controlled, so every step is linear in the size of the body.
package mailextract

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Detected is what a service attaches to a message.
type Detected struct {
	// Code is 4 to 8 digits without separators, or a code with letters exactly as shown
	// ("K7PX92", "4F2-K9Q"). "" when the message has none.
	Code string `json:"code"`
	Link *Link  `json:"link,omitempty"`
}

const (
	maxText       = 64 << 10 // visible characters, not HTML
	maxSubject    = 1 << 10
	maxCandidates = 200
	cutPreview    = 180 // previews this long may have been cut
)

// Detect looks for a code and a link in one message. Any argument may be empty.
func Detect(subject, text, htmlBody string) Detected {
	d := Detected{Code: FindCode(0, subject, text, htmlBody)}
	if links := Links(subject, htmlBody, text); len(links) > 0 {
		d.Link = &links[0]
	}
	return d
}

// DetectPreview is Detect for a list entry that only has the beginning of the text. It never
// returns a link, and ignores the last word of a long preview: both may be cut short.
func DetectPreview(subject, preview string) Detected {
	if utf8.RuneCountInString(preview) >= cutPreview {
		cut := strings.TrimRightFunc(strings.TrimRight(strings.TrimSuffix(preview, "..."), "…"), func(r rune) bool {
			return r == '-' || unicode.IsDigit(r) || unicode.IsLetter(r)
		})
		if strings.ContainsFunc(preview[len(cut):], unicode.IsDigit) { // maybe one group of several
			cut = strings.TrimRightFunc(cut, func(r rune) bool {
				return r == '-' || unicode.IsDigit(r) || unicode.IsSpace(r)
			})
		}
		preview = cut
	}
	return Detected{Code: FindCode(0, subject, preview, "")}
}

// Text returns the visible text of an HTML body on one line, entities decoded.
func Text(htmlBody string) string {
	text, _ := parse(htmlBody, true)
	return strings.ReplaceAll(text, "\n", " ")
}

// Lines returns the visible text of a message, one line per paragraph or table cell. Services that
// store a preview must cut it from this: without line breaks an address runs into the code.
func Lines(text, htmlBody string) string {
	if out, _ := parse(text, true); out != "" {
		return out
	}
	out, _ := parse(htmlBody, false)
	return out
}

// space matches what a reader sees as white space. RE2's \s is ASCII only.
const space = `[\t\n\v\f\r \x{00a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}]`

var spaceRe = regexp.MustCompile(space + `+`)

// oneLine also composes accents: the word lists hold "ã", not "a" + "◌̃".
func oneLine(s string) string {
	return strings.Trim(spaceRe.ReplaceAllString(norm.NFC.String(s), " "), " ")
}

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

// before and after return up to n characters on that side of position i.
func before(s string, i, n int) string {
	start := i
	for ; n > 0 && start > 0; n-- {
		_, size := utf8.DecodeLastRuneInString(s[:start])
		start -= size
	}
	return s[start:i]
}

func after(s string, i, n int) string {
	end := i
	for ; n > 0 && end < len(s); n-- {
		_, size := utf8.DecodeRuneInString(s[end:])
		end += size
	}
	return s[i:end]
}
