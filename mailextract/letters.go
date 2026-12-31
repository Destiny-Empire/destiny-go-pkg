package mailextract

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Codes with letters ("K7PX92", "4F2-K9Q") look like many other things: promo codes, order and
// device names, plain words. So a number may be a code by standing near the right word, but a
// token with letters only when the mail points at it: "code: X", "X is your code", or X alone on
// its line under a line that announces a code.

// shape says how much a token looks like a code by itself.
type shape int

const (
	notCode shape = iota
	wordy         // capitals, mixed case or hyphenated words: could be plain language
	named         // "OAuth2", "SAVE20": letters, then digits
	random        // letters and digits mixed
)

const (
	letterPenalty = 5 // digits win a tie
	lineCost      = 10
	lineStep      = 20
	lineContext   = 3 // lines above a code that may announce it
)

var (
	tokenWordRe = regexp.MustCompile(`[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*`)
	spacedRe    = regexp.MustCompile(`\b[A-Z0-9](?: [A-Z0-9]){3,9}\b`)
	namedRe     = regexp.MustCompile(`^(?:[A-Za-z]{4,}\d{1,4}|[A-Za-z]{2,}(?:19|20)\d\d|[A-Z]?[a-z]{2,}[A-Za-z]*\d+)$`)
	measureRe   = regexp.MustCompile(`(?i)^\d+(?:st|nd|rd|th|[kmgt]i?b|[kmgt]?bps|[km]?hz|k|m|x|h|p|px|pt|am|pm|min|mins|minutes?|hrs?|hours?|days?|sec|secs|seconds?|usd|vnd|eur|gbp|phut|gio|ngay)$`)
	wrapRe      = regexp.MustCompile(`^[ "'(<*:.\[-]*|[ "')>*.,!\]-]*$`)

	saysTailRe = regexp.MustCompile(`(?i)(?:(?:^| )(?:is|are|là|la|es|é|est|ist|lautet|è|jest|är|este|είναι|adalah|ialah)|:|是|为|為|は|는|은)[ :"'(<*\[-]*$`)
	isYoursRe  = regexp.MustCompile(`(?i)^["')>*\]]* ?(?:(?:is|là|la|es|é|est|ist|è|to|jest|är|er|este|adalah|ialah) |是|为|為|は|가|이)`)
	fromToRe   = regexp.MustCompile(`(?i)(?:^| )(?:by|from|at|on|via|in|with|của|tại|từ|bởi|lúc)[ :"'(<*\[-]*$`)
	purposeRe  = regexp.MustCompile(`(?i)^ (?:for|to|để|cho|pour|para|für|zum|per|для|dla|için|untuk) `)
	offerRe    = regexp.MustCompile(`(?i)\b(?:save (?:up to |an extra )?[$€£₫\d]|shop (?:now|the|our|online)|new season|redeem|credits)|miễn phí vận chuyển|đổi quà`)
	subjectRe  = regexp.MustCompile(`(?i)^(?: ?[-–:|])? .{0,60}$`)
	pairRe     = regexp.MustCompile(`\b[A-Z0-9]{3,4} [A-Z0-9]{3,4}\b`)
	// "verify your email address:": what the code is for, not a label like "user:".
	objectRe = regexp.MustCompile(`(?i)(?:(?:^| )(?:your|my|this|a|new|the) (?:[a-z-]+ ){0,2}|(?:verify|confirm|validate|xác minh|xác nhận|xác thực) (?:địa chỉ )?)(?:e-?mail(?: address)?|address|device|browser|workspace|phone(?: number)?|computer|team)[ :."']*$`)
	endRe    = regexp.MustCompile(`^["')>*\]]*(?:$|[.,;!?])`)

	purposeWord = wordList(`verify|validate|confirm|sign[- ]?in|log[- ]?in|authenticate|access|xác minh|xác nhận|xác thực|đăng nhập`)
	pointWord   = wordList(actionWords + `|below|following|here is|here['’]s|type|provide|dưới|sau|sau đây|duoi|sau day|siguiente|suivant|folgenden?|seguente|следующий`)
	sentWord    = wordList(`sent|texted|emailed|requested|expired|used|gửi|yêu cầu|hết hạn`)
	promoWord   = wordList(`off|discounts?|sale|coupons?|vouchers?|promo|promotions?|checkout|pre-?sale|gifts?|rewards?|deals?|free ?ship(?:ping)?|refer|referral|giảm|giảm giá|giam gia|khuyến mãi|khuyen mai|ưu đãi|uu dai|quà|quà tặng|tặng|đơn hàng|don hang|mua sắm` +
		`|descuento|desconto|cupón|cupom|remise|réduction|rabatt|gutschein|sconto|korting|скидк[аиу]|промокод|zniżki|rabat|indirim|diskon|优惠|折扣|割引|クーポン|할인|쿠폰|ส่วนลด|خصم`)
	// More nouns whose value has letters.
	letterOther = wordList(`(?:referral|refer|invite|invitation|source|qr|bar|dress|employee|student|staff|member|item|licen[sc]e|swift|model|build|deploy|exit|status|short|colou?r|hex|game|cheat|affiliate|friend|partner|store|shop|plan|course|class|flight|sort|bank|branch|sale|gift card|meeting|room|airport|currency|language|wifi|wi-fi|unlock pattern) (?:codes?|pin)` +
		`|(?:mã|ma) (?:nhân viên|sinh viên|học viên|học sinh|thành viên|hội viên|kh|sp|nv|sv|lớp|phòng|chuyến bay|qr|vạch|nguồn|lỗi|màu|giới thiệu|mời|hàng|số|bưu cục|hồ sơ|hợp đồng|định danh|swift|chứng khoán|môn|tài sản|thẻ|ưu đãi|quà|quà tặng|cửa hàng|chi nhánh|máy)` +
		`|codes? (?:review|of|block|base|snippet|freeze)|users?|user ?name|e-?mail|device|browser|location|ip|address|version|model|name|method|domain|server|host|room|flight|branch|commit|team|workspace|project|computer|phone|windows|build|valid for|expires in|tên|thiết bị|trình duyệt|người dùng|phiên bản|nhân viên|phòng|chuyến bay|máy|địa chỉ|usuario|dispositivo|appareil|gerät|устройство`)
	accountWord = wordList(`accounts?|tài khoản|tai khoan`)
	// Capitals that are greetings, buttons or the rest of a sentence.
	plainWord = wordList(`hello|dear|thanks|thank|welcome|note|notice|important|warning|alert|attention|team|support|help|here|below|above|this|that|your|code|codes|pin|otp|login|logout|signin|signup|sign|verify|verified|confirm|continue|submit|copy|paste|open|click|start|next|done|cancel|enter|view|reset|update|security|account|email|mail|password|access|activate|expired|expires|invalid|valid|void|ready|sent|used|required|pending|confirmed|approved|private|secret|confidential|never|only|once|not|unsubscribe|privacy|terms|google|apple|facebook|microsoft|amazon|steam|slack|discord|github|paypal|netflix|tiktok|telegram|zalo|shopee|lazada|momo|xin|chao|kinh|gui|quy|khach|luu|cam|nhap|dang|khong|chia|tiep|xac|minh|nhan|huy|sao|chep`)
)

// classify returns the shape of a token.
func classify(token string) shape {
	groups := strings.Split(token, "-")
	digits, uppers, lowers, turns := 0, 0, 0, 0
	for i, r := range token {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r >= 'A' && r <= 'Z':
			uppers++
			if i > 0 && token[i-1] >= 'a' && token[i-1] <= 'z' {
				turns++
			}
		case r != '-':
			lowers++
		}
	}
	n := digits + uppers + lowers
	if uppers+lowers == 0 || n < 4 {
		return notCode
	}
	if len(groups) == 1 {
		switch {
		case n > maxCode || measureRe.MatchString(token):
			return notCode
		case digits > 0 && namedRe.MatchString(token):
			return named
		case digits > 0:
			return random
		case (lowers == 0 && n <= 8) || (turns >= 2 && n >= 6):
			return wordy
		}
		return notCode
	}
	same, long := true, true
	for _, g := range groups {
		same = same && len(g) == len(groups[0])
		long = long && len(g) >= 3 && len(g) <= 8
	}
	if len(groups) == 2 && len(groups[1]) >= 4 && strings.Trim(groups[1], "0123456789") == "" && !mixed(groups[0]) {
		return notCode // "META-4829": a name, then the code
	}
	switch {
	case !long || len(groups) > 4 || (uppers > 0 && lowers > 0):
		return notCode
	case same && len(groups[0]) <= 5 && digits > 0:
		return random
	case same && len(groups[0]) <= 5 && len(groups) <= 3, // XKD-WQP, ybdrc-ktlnp
		len(groups) == 4 && digits == 0 && uppers == 0: // sunny-river-blue-moss
		return wordy
	}
	return notCode
}

func size(token string) int { return len(token) - strings.Count(token, "-") }

type token struct {
	from, to int
	code     string
	shape    shape
}

// tokens returns what looks like a code with letters in one line.
func tokens(line string, length int) []token {
	var out []token
	add := func(from, to int, code string) {
		prev, _ := utf8.DecodeLastRuneInString(line[:from])
		next, w := utf8.DecodeRuneInString(line[to:])
		// Not inside a word, an address, a file name or a hashtag.
		if (unicode.IsLetter(prev) && !joined(prev)) || (unicode.IsLetter(next) && !joined(next)) || strings.ContainsRune("@._/\\#=&%$~+-", prev) || strings.ContainsRune("@_/\\=&%$~+", next) {
			return
		}
		if after, _ := utf8.DecodeRuneInString(line[to+w:]); (next == '.' || next == ':') && (unicode.IsLetter(after) || unicode.IsDigit(after)) {
			return
		}
		if s := classify(code); s != notCode && (length == 0 || size(code) == length) {
			out = append(out, token{from, to, code, s})
		}
	}
	for _, m := range tokenWordRe.FindAllStringIndex(line, -1) {
		if m[1]-m[0] >= 4 {
			add(m[0], m[1], line[m[0]:m[1]])
		}
	}
	for _, m := range pairRe.FindAllStringIndex(line, -1) { // "J2K 8PL"
		if a, b, _ := strings.Cut(line[m[0]:m[1]], " "); len(a) == len(b) && mixed(a) && mixed(b) {
			add(m[0], m[1], a+b)
		}
	}
	for _, m := range spacedRe.FindAllStringIndex(line, -1) {
		add(m[0], m[1], strings.ReplaceAll(line[m[0]:m[1]], " ", ""))
	}
	return out
}

func mixed(s string) bool {
	return strings.ContainsAny(s, "0123456789") && strings.Trim(s, "0123456789") != ""
}

// partOfLetterCode: the "1234" of "ABCD-1234-EFGH", not the one of "G-1234" or "OTP-1234".
func partOfLetterCode(s string, from, to int) bool {
	if (from == 0 || s[from-1] != '-') && (to == len(s) || s[to] != '-') {
		return false
	}
	isPart := func(c byte) bool { return c == '-' || (c >= '0' && c <= '9') || isNameStart(c) }
	limit := 0
	for ; from > 0 && isPart(s[from-1]) && limit < 32; from-- {
		limit++
	}
	for ; to < len(s) && isPart(s[to]) && limit < 64; to++ {
		limit++
	}
	whole := s[from:to]
	return classify(whole) == random && !hasWord(codeWord, whole)
}

// block is a line of the mail with what its words say, computed once.
type block struct {
	text      string
	announces bool // names a code, and nothing after that takes it over
	strong    bool // says which code
	points    bool // tells the reader to look for it
}

func newBlock(line string) block {
	b := block{text: line}
	text := line
	if utf8.RuneCountInString(text) > 2*codeContext { // the end is what is next to the code
		text = before(text, len(text), 4*codeContext)
	}
	others := codeOthers(text)
	w, ok := lastOutside(words(codeWord, text), others)
	if !ok {
		return b
	}
	b.announces = true
	if n := len(others); n > 0 && others[n-1].from >= w.to && strings.Trim(text[others[n-1].to:], ` :."'`) == "" && !isPurpose(text) {
		b.announces = false // "enter the code for order:"
	}
	b.strong = len(outside(words(strongWord, text), others)) > 0
	rest := strings.Trim(text[w.to:], ` :."'`)
	b.points = rest == "" || strings.HasSuffix(text, ":") || (hasWord(pointWord, text) && !hasWord(sentWord, text[w.to:]))
	return b
}

// codeOthers finds the nouns that own a value which is not a sign-in code. An account does not:
// it is what most codes are for.
func codeOthers(s string) []span {
	others := outside(words(otherWord, s), words(ownAccount, s))
	others = append(outside(others, words(accountWord, s)), words(letterOther, s)...)
	last := 0
	for i := range others { // the last one matters
		if others[i].to > others[last].to {
			last = i
		}
	}
	if len(others) > 0 {
		others[last], others[len(others)-1] = others[len(others)-1], others[last]
	}
	return others
}

// lineAbove looks above line i for the one that announces what stands alone on it.
func lineAbove(blocks []string, i int, memo map[int]block) (b block, distance int, ok bool) {
	for d := 1; d <= lineContext && i-d >= 0; d++ {
		b, seen := memo[i-d]
		if !seen {
			b = newBlock(blocks[i-d])
			memo[i-d] = b
		}
		if b.announces {
			return b, d, d == 1 || b.points
		}
		if strings.HasSuffix(b.text, ":") || len(codeOthers(clip(b.text, 4*codeContext))) > 0 {
			return b, d, false // a label of its own
		}
	}
	return b, 0, false
}

func isPromo(s string) bool {
	return strings.Contains(s, "%") || offerRe.MatchString(s) || hasWord(promoWord, s)
}

// isOffer is stricter, for digits: they are rarely promo codes.
func isOffer(s string) bool {
	return offerRe.MatchString(s) || strings.Contains(s, "% off")
}

// isPurpose: s ends in the thing the code unlocks.
func isPurpose(s string) bool {
	return objectRe.MatchString(s) && hasWord(purposeWord, s) && !hasWord(sentWord, s)
}

// lineCode looks for digits alone on a line, under one that announces them. Closeness alone
// fails when that sentence is long or mentions an account or an order.
func lineCode(length int, blocks []string) candidate {
	best, memo := candidate{}, map[int]block{}
	for i, line := range blocks {
		if i == 0 || len(line) < 4 || len(line) > 40 {
			continue
		}
		raw := wrapRe.ReplaceAllString(line, "")
		code := sepRe.ReplaceAllString(raw, "")
		if len(code) < 4 || len(code) > maxDigits || (length != 0 && len(code) != length) || digitsRe.FindString(code) != code || numberRe.FindString(raw) != raw || strings.ContainsAny(line, "+$") {
			continue
		}
		if dubiousRe.MatchString(code) || (code != raw && looksLikeNonCode(raw)) {
			continue
		}
		b, d, ok := lineAbove(blocks, i, memo)
		if sentToPhone(b.text, code) {
			continue
		}
		if cost := lineCost + lineStep*(d-1); ok && b.points && (b.strong || !isPromo(b.text)) && (best.code == "" || cost < best.cost) {
			best = candidate{code, cost}
		}
	}
	return best
}

// letterCode looks for a code with letters.
func letterCode(length int, blocks []string) candidate {
	best, memo, seen := candidate{}, map[int]block{}, 0
	for i, line := range blocks {
		found := tokens(line, length)
		if len(found) == 0 {
			continue
		}
		alone := ""
		if len(line) <= 64 {
			alone = strings.Trim(wrapRe.ReplaceAllString(line, ""), " ")
		}
		near := words(anyWord, line)
		for _, t := range found {
			if t.shape == wordy && hasWord(plainWord, t.code) {
				continue
			}
			var cost int
			var ok bool
			if alone == line[t.from:t.to] {
				cost, ok = aloneCost(blocks, i, t, memo)
			} else {
				// Nothing in this line announces it, and it does not start the line.
				const window = codeContext * utf8.UTFMax
				for len(near) > 0 && near[0].to < t.from-window {
					near = near[1:]
				}
				if t.from > codeContext && (len(near) == 0 || near[0].from > t.to+window) {
					continue
				}
				if seen++; seen > maxCandidates {
					return best
				}
				lead := before(line, t.from, codeContext)
				if first, _ := utf8.DecodeRuneInString(line); i > 0 && len(lead) == t.from && unicode.IsLower(first) { // a wrapped line
					prev := blocks[i-1]
					lead = before(prev, len(prev), codeContext) + " " + lead
				}
				cost, ok = inlineCost(lead, after(line, t.to, codeContext), t)
			}
			if !ok || (best.code != "" && cost+letterPenalty >= best.cost) {
				continue
			}
			if t.shape == wordy && namesSomething(blocks, t.code) {
				continue
			}
			best = candidate{t.code, cost + letterPenalty}
		}
	}
	return best
}

// namesSomething: capitals used again elsewhere are a name, not a code.
func namesSomething(blocks []string, code string) bool {
	count := 0
	for _, line := range blocks {
		for rest := line; ; {
			i := indexFold(rest, code)
			if i < 0 {
				break
			}
			if count++; count > 1 && rest[i:i+len(code)] != code || count > 3 {
				return true
			}
			rest = rest[i+len(code):]
		}
	}
	return count > 1 && !strings.ContainsRune(code, '-')
}

// indexFold is strings.Index for an ASCII needle, ignoring case.
func indexFold(s, needle string) int {
	for i := 0; i+len(needle) <= len(s); i++ {
		if s[i]|0x20 == needle[0]|0x20 && strings.EqualFold(s[i:i+len(needle)], needle) {
			return i
		}
	}
	return -1
}

func aloneCost(blocks []string, i int, t token, memo map[int]block) (int, bool) {
	b, d, ok := lineAbove(blocks, i, memo)
	looksRandom := t.shape == random || (b.strong && strings.Contains(t.code, "-"))
	if !ok || (!b.points && (!looksRandom || hasWord(sentWord, b.text))) {
		return 0, false
	}
	if t.shape == wordy && d > 1 {
		return 0, false
	}
	promo := b.text
	if i+1 < len(blocks) {
		promo += " " + clip(blocks[i+1], 4*codeContext)
	}
	if !b.strong && (t.shape == named || isPromo(promo) || isPromo(blocks[0])) {
		return 0, false
	}
	return lineCost + lineStep*(d-1), true
}

// forSignIn: "to verify your email", but not "to confirm your order".
func forSignIn(trail string) bool {
	return hasWord(purpose, trail) && len(outside(words(otherWord, trail), append(words(ownAccount, trail), words(accountWord, trail)...))) == 0
}

// inlineCost judges a token by the sentence around it.
func inlineCost(lead, trail string, t token) (int, bool) {
	promo := isPromo(lead + " " + trail)
	previous := ""
	if ends := sentenceRe.FindAllStringIndex(lead, -1); ends != nil {
		end := ends[len(ends)-1][1]
		previous, lead = lead[:end], lead[end:]
	}
	if end := sentenceRe.FindStringIndex(trail); end != nil {
		trail = trail[:end[0]]
	}
	others := codeOthers(lead)
	word, found := lastOutside(words(codeWord, lead), others)
	shouting := lead == strings.ToUpper(lead) && lead != strings.ToLower(lead)

	if found {
		gap := lead[word.to:]
		strong := len(outside(words(strongWord, lead), others)) > 0
		says := saysTailRe.FindStringIndex(gap)
		if !strong && (promo || t.shape == named) {
			return 0, false
		}
		// The strong word may follow the noun: "código de verificación: X".
		tight := tightRe.MatchString(gap)
		if says != nil {
			middle := gap[:says[0]]
			if n := len(others); n > 0 && others[n-1].from >= word.to && strings.Trim(lead[others[n-1].to:word.to+says[0]], " ") == "" && !isPurpose(lead) {
				return 0, false // "a code was requested for user: X"
			}
			if fromToRe.MatchString(middle) {
				return 0, false
			}
			if t.shape != random && ((t.shape == wordy && shouting) || !endRe.MatchString(trail)) {
				return 0, false
			}
			if tight || strings.Trim(middle, " ") == "" || strong || purposeRe.MatchString(middle) || hasWord(purpose, middle) {
				return utf8.RuneCountInString(gap), true
			}
			return 0, false
		}
		if tight && t.shape == random && (strong || forSignIn(trail)) {
			return utf8.RuneCountInString(gap), true
		}
		return 0, false
	}
	if promo || t.shape == wordy {
		return 0, false
	}

	// "K7PX92 is your verification code"
	if m := isYoursRe.FindStringIndex(trail); m != nil && len(others) == 0 {
		after := codeOthers(trail)
		if w := outside(words(codeWord, trail), after); len(w) > 0 && (len(after) == 0 || w[0].to < after[0].from) {
			return afterPenalty, true
		}
	}
	if t.shape != random {
		return 0, false
	}
	// "K7PX92 - Acme verification code"
	if strings.Trim(lead, ` "'(<*[`) == "" && previous == "" && subjectRe.MatchString(trail) {
		if b := newBlock(trail); b.announces && b.strong && b.points && !strings.HasSuffix(trail, ":") {
			return afterPenalty, true
		}
	}
	// "Use K7PX92 to sign in"
	if a := words(action, lead); len(a) > 0 && strings.Trim(lead[a[len(a)-1].to:], ` "'(<*:`) == "" {
		if forSignIn(trail) {
			return afterPenalty, true
		}
	}
	// "Enter this code to sign in. K7PX92"
	if strings.Trim(lead, ` "'(<*:`) == "" && previous != "" && endRe.MatchString(trail) {
		if b := newBlock(strings.TrimRight(previous, " ")); b.announces && b.points {
			return otherSentence, true
		}
	}
	return 0, false
}

var (
	dotsRe  = regexp.MustCompile(`(?:^|[^0-9A-Za-z])[0-9A-Z](?: ?[|·•∙] ?[0-9A-Z]){3,9}(?:$|[^0-9A-Za-z])`)
	rangeRe = regexp.MustCompile(`(\d{4}) ?[–—] ?(\d{4})`) // opening hours, years
	dotRe   = regexp.MustCompile(`(\d)[·•∙](\d)`)
	dotsSep = regexp.MustCompile(` ?[|·•∙] ?`)
)

// fold rewrites characters that only look different: digits of other scripts, full-width forms,
// dashes and invisible characters. It keeps line breaks.
func fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range rangeRe.ReplaceAllString(s, "$1/$2") {
		if r < 0x80 {
			b.WriteRune(r)
			continue
		}
		switch {
		case r >= '！' && r <= '～': // full width
			r -= '！' - '!'
			b.WriteRune(r)
			if strings.ContainsRune(",.:;!?", r) {
				b.WriteByte(' ')
			}
		case unicode.IsDigit(r):
			b.WriteByte('0' + digitValue(r))
		case r == '。':
			b.WriteString(". ")
		case r == '、', r == '،':
			b.WriteString(", ")
		case strings.ContainsRune("【】「」『』《》“”„«»", r):
			b.WriteByte(' ')
		case r >= 0x2010 && r <= 0x2015, r == 0x2212:
			b.WriteByte('-')
		case unicode.Is(unicode.Cf, r), r == 0x034f: // zero width, soft hyphen, direction marks
		default:
			b.WriteRune(r)
		}
	}
	out := b.String()
	if strings.ContainsAny(out, "|·•∙") {
		out = dotsRe.ReplaceAllStringFunc(out, func(m string) string { return dotsSep.ReplaceAllString(m, " ") })
		out = dotRe.ReplaceAllString(out, "$1 $2")
	}
	return out
}

// digitValue: every script has its ten digits in a row, and ranges of the table start at zero.
func digitValue(r rune) byte {
	for _, t := range unicode.Nd.R16 {
		if r <= rune(t.Hi) {
			return byte((r - rune(t.Lo)) % 10)
		}
	}
	for _, t := range unicode.Nd.R32 {
		if r <= rune(t.Hi) {
			return byte((r - rune(t.Lo)) % 10)
		}
	}
	return 0
}
