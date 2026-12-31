package mailextract

import (
	"regexp/syntax"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

type span struct{ from, to int }

// wordSet finds whole words and phrases, ignoring case: first word → phrases, longest first.
// A regexp with this many alternatives costs microseconds per character.
type wordSet map[string][]string

// wordList builds a wordSet from a regexp made of literals, groups, "|", "?" and classes, all
// lower case.
func wordList(pattern string) wordSet {
	re, err := syntax.Parse(norm.NFC.String(pattern), syntax.Perl)
	if err != nil {
		panic(err)
	}
	set := wordSet{}
	for _, p := range expand(re) {
		first := p[:wordEnd(p, 0)]
		set[first] = append(set[first], p)
	}
	for _, phrases := range set {
		slices.SortFunc(phrases, func(a, b string) int { return len(b) - len(a) })
	}
	return set
}

// expand lists every string a finite pattern matches.
func expand(re *syntax.Regexp) []string {
	switch re.Op {
	case syntax.OpEmptyMatch:
		return []string{""}
	case syntax.OpLiteral:
		return []string{string(re.Rune)}
	case syntax.OpCharClass:
		var out []string
		for i := 0; i < len(re.Rune); i += 2 {
			for r := re.Rune[i]; r <= re.Rune[i+1]; r++ {
				out = append(out, string(r))
			}
		}
		return out
	case syntax.OpQuest:
		return append(expand(re.Sub[0]), "")
	case syntax.OpAlternate:
		var out []string
		for _, sub := range re.Sub {
			out = append(out, expand(sub)...)
		}
		return out
	case syntax.OpConcat:
		out := []string{""}
		for _, sub := range re.Sub {
			var next []string
			for _, tail := range expand(sub) {
				for _, head := range out {
					next = append(next, head+tail)
				}
			}
			out = next
		}
		return out
	}
	panic("mailextract: unsupported pattern " + re.String())
}

// joined reports scripts that glue words together (no spaces, or prefixes as in Arabic) or use
// marks that are not letters: there every character starts a word.
func joined(r rune) bool {
	return r >= 0x590 && (r == 'ー' || unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul,
		unicode.Thai, unicode.Devanagari, unicode.Arabic, unicode.Hebrew))
}

// wordEnd returns the end of the word at s[i]: letters, with one digit in front allowed ("2fa").
func wordEnd(s string, i int) int {
	if r, size := utf8.DecodeRuneInString(s[i:]); joined(r) {
		return i + size
	}
	if i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if !unicode.IsLetter(r) || joined(r) {
			break
		}
		i += size
	}
	return i
}

// words returns the matches in s, in order and not overlapping.
func words(set wordSet, s string) []span {
	var out []span
	for i := 0; i < len(s); {
		end := wordEnd(s, i)
		if end == i {
			_, size := utf8.DecodeRuneInString(s[i:])
			i += size
			continue
		}
		next := end
		for _, p := range set[strings.ToLower(s[i:end])] {
			if n := foldPrefix(s[i:], p); n > 0 {
				last, _ := utf8.DecodeLastRuneInString(p)
				if r, _ := utf8.DecodeRuneInString(s[i+n:]); !unicode.IsLetter(r) || joined(r) || joined(last) {
					out = append(out, span{i, i + n})
					next = i + n
					break
				}
			}
		}
		i = next
	}
	return out
}

func hasWord(set wordSet, s string) bool { return len(words(set, s)) > 0 }

// foldPrefix returns the length of the prefix of s equal to the lower-case p, 0 if there is none.
func foldPrefix(s, p string) int {
	i := 0
	for _, want := range p {
		r, size := utf8.DecodeRuneInString(s[i:])
		if size == 0 || unicode.ToLower(r) != want {
			return 0
		}
		i += size
	}
	return i
}
