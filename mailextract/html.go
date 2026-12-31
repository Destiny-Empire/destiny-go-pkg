package mailextract

import (
	"html"
	"regexp"
	"strings"
)

// anchor is one <a href> of a body.
type anchor struct {
	href, label string
	lead        string // the text before it, back to the previous link
}

const maxLabel = 120

// Only entities closed by ";": in a URL "&copy=2" is a parameter, not a © sign.
var entityRe = regexp.MustCompile(`(?i)&(?:amp|quot|apos|lt|gt|#\d{1,7}|#x[0-9a-f]{1,6});`)

// In text any entity counts, but still not "&copy=2": the text may show a URL.
var textEntityRe = regexp.MustCompile(`(?i)&(?:[a-z][a-z0-9]{1,31};|#\d{1,7};|#x[0-9a-f]{1,6};|nbsp)`)

// parse walks an HTML body once and returns its visible text on one line and its links.
// Mail HTML is often malformed, so nothing here depends on tags being balanced.
func parse(s string) (string, []anchor) {
	var text strings.Builder
	var anchors []anchor
	var open *anchor
	var alt string
	start, prevEnd := 0, 0
	closeAnchor := func() {
		if open == nil {
			return
		}
		if open.label = visible(clip(text.String()[start:], 4*maxLabel)); open.label == "" { // image button
			open.label = visible(alt)
		}
		if r := []rune(open.label); len(r) > maxLabel {
			open.label = string(r[:maxLabel])
		}
		anchors = append(anchors, *open)
		open, prevEnd = nil, text.Len()
	}

	lastGT := strings.LastIndexByte(s, '>')
	headEnd, body := 0, 0 // next positions, remembered so that many <head> stay linear
	for i := 0; i < len(s); {
		lt := strings.IndexByte(s[i:], '<')
		if lt < 0 {
			text.WriteString(s[i:])
			break
		}
		text.WriteString(s[i : i+lt])
		i += lt
		if i > lastGT { // no tag can end here
			text.WriteString(s[i:])
			break
		}
		if strings.HasPrefix(s[i:], "<!--") {
			end := strings.Index(s[i+2:], "-->")
			if end < 0 {
				break
			}
			i += 2 + end + 3
			text.WriteByte(' ')
			continue
		}
		t, end := parseTag(s, i)
		if end == 0 { // a plain "<"
			text.WriteByte('<')
			i++
			continue
		}
		if t.name != "wbr" { // may sit inside a URL
			text.WriteByte(' ')
		}
		i = end
		switch t.name {
		case "script", "style":
			if end = indexTag(s, i, "/"+t.name); end < 0 {
				i = len(s)
			} else {
				i = end
			}
		case "head":
			if headEnd >= 0 && headEnd <= i {
				headEnd = indexTag(s, i, "/head")
			}
			if body >= 0 && body < i {
				body = indexTag(s, i, "body")
			}
			// Without </head>, <body> ends it.
			stop := headEnd
			if stop < 0 || (body >= 0 && body < stop) {
				stop = body
			}
			if stop >= 0 {
				i = stop
			}
		case "a":
			closeAnchor()
			if t.href != "" && len(anchors) < maxCandidates {
				start, alt = text.Len(), ""
				open = &anchor{
					href: strings.TrimSpace(entityRe.ReplaceAllStringFunc(t.href, html.UnescapeString)),
					lead: visible(before(text.String()[prevEnd:], start-prevEnd, linkContext)),
				}
			}
		case "/a":
			closeAnchor()
		default:
			if alt == "" {
				alt = t.alt
			}
		}
	}
	closeAnchor()
	return visible(clip(text.String(), 4*maxText)), anchors
}

func visible(s string) string {
	return oneLine(textEntityRe.ReplaceAllStringFunc(s, html.UnescapeString))
}

type tag struct{ name, href, alt string }

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }

func isNameStart(c byte) bool { return c|0x20 >= 'a' && c|0x20 <= 'z' }

// parseTag reads the tag at s[i] and returns the position after it, 0 if s[i] is a plain "<".
func parseTag(s string, i int) (tag, int) {
	j := i + 1
	if j < len(s) && (s[j] == '/' || s[j] == '!' || s[j] == '?') {
		j++
	}
	if j >= len(s) || (j == i+1 && !isNameStart(s[j])) {
		return tag{}, 0
	}
	for j < len(s) && !isSpace(s[j]) && s[j] != '>' && (s[j] != '/' || j == i+1) {
		j++
	}
	t := tag{name: strings.ToLower(clip(s[i+1:j], 16))}
	for j < len(s) {
		for j < len(s) && (isSpace(s[j]) || s[j] == '/') {
			j++
		}
		if j >= len(s) {
			break
		}
		if s[j] == '>' {
			return t, j + 1
		}
		from := j
		for j++; j < len(s) && !isSpace(s[j]) && s[j] != '=' && s[j] != '>'; j++ {
		}
		name, value := s[from:j], ""
		k := j
		for k < len(s) && isSpace(s[k]) {
			k++
		}
		if k < len(s) && s[k] == '=' {
			for k++; k < len(s) && isSpace(s[k]); k++ {
			}
			from = k
			if k < len(s) && (s[k] == '"' || s[k] == '\'') {
				end := strings.IndexByte(s[k+1:], s[k])
				if end < 0 { // unclosed quote: the tag ends at the next ">"
					if end = strings.IndexByte(s[k:], '>'); end < 0 {
						return t, len(s)
					}
					return t, k + end + 1
				}
				value, j = s[k+1:k+1+end], k+end+2
			} else {
				for k < len(s) && !isSpace(s[k]) && s[k] != '>' {
					k++
				}
				value, j = s[from:k], k
			}
		}
		switch strings.ToLower(clip(name, 16)) {
		case "href":
			if t.href == "" {
				t.href = value
			}
		case "alt", "title", "aria-label":
			if t.alt == "" {
				t.alt = clip(value, 4*maxLabel)
			}
		}
	}
	return t, len(s)
}

// indexTag returns the position after the next tag with this name, for "body" the position of
// the tag itself; -1 if there is none.
func indexTag(s string, i int, name string) int {
	for {
		lt := strings.IndexByte(s[i:], '<')
		if lt < 0 {
			return -1
		}
		i += lt + 1
		end := i + len(name)
		if end > len(s) || !strings.EqualFold(s[i:end], name) || (end < len(s) && isNameStart(s[end])) {
			continue
		}
		if name == "body" {
			return i - 1
		}
		if gt := strings.IndexByte(s[end:], '>'); gt >= 0 {
			return end + gt + 1
		}
		return len(s)
	}
}
