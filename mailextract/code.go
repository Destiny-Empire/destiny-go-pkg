package mailextract

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	codeWords   = `otp|codes?|passcode|pin|one[- ]?time|2fa|mã|mật khẩu|mat khau|xác minh|xac minh|ma (?:otp|pin|xac nhan|xac minh|xac thuc|kich hoat|dang nhap|bao mat|cua ban)`
	strongWords = `otp|passcode|one[- ]?time|verification|verify|confirmation|confirm|activation|activate|(?:security|login|access|sign[- ]?in)[- ]code|authentication|authenticate|2fa|two[- ]factor|mã otp|ma otp|mã bảo mật|ma bao mat|(?:xác|xac)[- ](?:minh|thực|thuc|nhận|nhan)|(?:kích|kich)[- ](?:hoạt|hoat)|(?:đăng|dang)[- ](?:nhập|nhap)`
	actionWords = `use|enter|input|copy|paste|submit|nhập|nhap|dùng|dung|sử dụng|su dung`
)

// Every pattern below runs on oneLine text, so a plain space is the only white space.
var (
	linkTextRe = regexp.MustCompile(`(?i)\[[^\]]*(?:https?://|www\.)[^\]]*\]`)
	linkRe     = regexp.MustCompile(`(?i)\b(?:https?://|www\.)[^ ]+`)

	// 482913 | 482 913, 482-913 | 4 8 2 9 1 3
	numberRe = regexp.MustCompile(`\b(?:\d{2,4}(?:[- ]\d{2,4}){1,3}|\d(?: \d){3,7}|\d+)\b`)
	digitsRe = regexp.MustCompile(`\d+`)
	sepRe    = regexp.MustCompile(`[- ]`)

	// Words that announce a code.
	codeWord = wordList(codeWords)
	// Words specific enough to accept digits written in groups, or a code "for your order".
	strongWord = wordList(strongWords)
	// Nouns whose number is not a code. The compounds hide the "code"/"mã" inside them.
	otherWord = wordList(`(?:ref|reference|order|booking|tracking|promo|promotion|discount|coupon|voucher|gift|zip|postal|area|country|product|transaction|invoice|tax|error|customer|ticket) (?:code|pin|number|no)` +
		`|(?:mã|ma) (?:số thuế|so thue|đơn|don|đơn hàng|don hang|vận đơn|van don|giao dịch|giao dich|giảm giá|giam gia|khuyến mãi|khuyen mai|đặt chỗ|dat cho|yêu cầu|yeu cau|khách hàng|khach hang|vé|ve|sản phẩm|san pham|bưu chính|buu chinh|tham chiếu|tham chieu|hóa đơn|hoá đơn|hoa don)` +
		`|orders?|đơn|đơn hàng|don hang|vận đơn|van don|invoice|(?:hoá|hóa|hoa) (?:đơn|don)|receipt|booking|reservation|ticket|vé|case|request|yêu cầu|yeu cau|ref|reference|tracking|transaction|giao dịch|giao dich|payment|thanh toán|thanh toan|accounts?|ending|last (?:four|4)|đuôi|card|thẻ|tài khoản|tai khoan|customer|amount|total|số tiền|so tien|tổng|tong|discount|voucher|coupon|giảm giá|giam gia|khuyến mãi|khuyen mai|hotline|tổng đài|tong dai|phone|tel|call|gọi|điện thoại|dien thoai|id|ltd|inc|llc|jsc|street|suite|avenue|copyright`)
	// "to verify your account 829104" announces the code, not an account number.
	ownAccount = wordList(`(?:verify|confirm|activate|access|secure|unlock|(?:log|sign) in to) (?:your|my) account|(?:xác minh|xác thực|xác nhận|kích hoạt|đăng nhập|đăng nhập vào|xac minh|xac thuc|xac nhan|kich hoat|dang nhap|dang nhap vao) (?:tài khoản|tai khoan)`)
	place      = wordList(`street|st|avenue|ave|road|rd|parkway|pkwy|boulevard|blvd|drive|lane|suite|floor|đường|phường|quận`)
	// "Enter 445566 to confirm": an action before the number and a purpose near it.
	action    = wordList(actionWords)
	notAction = wordList(`(?:đăng|dang) (?:nhập|nhap)|nội dung|noi dung`)
	purpose   = wordList(`verify|log[- ]?in|sign[- ]?in|auth|authenticate|authentication|confirm|(?:xác|xac) (?:minh|nhận|nhan|thực|thuc)|(?:đăng|dang) (?:nhập|nhap)`)

	anyWord = wordList(codeWords + "|" + strongWords + "|" + actionWords)

	sentenceRe = regexp.MustCompile(`[.!?;] `)
	aloneRe    = regexp.MustCompile(`(?i)(?:^|[.!?;:]|[.!?;:] (?:it|this|that) is|[.!?;:] (?:đó|đây) là)[ "'(<*-]*(?:\d+ )?$`)
	saysRe     = regexp.MustCompile(`(?i)^(?: (?:của|cua) (?:bạn|ban))?(?: (?:is|là|la)|:)[ :"'(<-]*$`)
	copulaRe   = regexp.MustCompile(`(?i) (?:is|là|la)[ :"'(<]*$`)
	tightRe    = regexp.MustCompile(`(?i)^(?: (?:của|cua) (?:bạn|ban))?(?: (?:is|là|la))?[ :"'(<-]*$`)
	unitRe     = wordList(`vnd|vnđ|đ|đồng|dong|usd|eur|k|phút|phut|giờ|ngày|minutes?|hours?|days?|điểm|points?`)

	// Years, yyyymmdd dates and Vietnamese hotlines: codes only when right after the word.
	dubiousRe = regexp.MustCompile(`^(?:(?:19|20)\d{2}(?:(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01]))?|1[89]00(?:\d{4})?)$`)
	yearGroup = regexp.MustCompile(`(?:^|[- ])(?:19|20)\d{2}(?:[- ]|$)`)
)

const (
	codeContext   = 90
	trailContext  = 60
	sixDigitBonus = 10
	afterPenalty  = 30 // the word usually comes before the number
	otherSentence = 40
)

// FindCode returns the code of a message, looking at the text part first and at the HTML part
// when the text has none (it is often just "view the HTML version"). See Code for length.
func FindCode(length int, subject, text, htmlBody string) string {
	subject = clip(subject, maxSubject)
	if c := Code(length, subject, Text(text)); c != "" || htmlBody == "" {
		return c
	}
	return Code(length, subject, Text(htmlBody))
}

// Code returns the code in the given plain texts, "" if none. length 4..8 asks for exactly that
// many digits, 0 accepts 4 to 8. The number closest to a word that announces a code wins, with a
// small preference for 6 digits. Codes with letters are not recognised.
func Code(length int, values ...string) string {
	lo, hi := length, length
	if length == 0 {
		lo, hi = 4, 8
	} else if length < 4 || length > 8 {
		return ""
	}
	var parts []string
	for _, v := range values {
		if v = oneLine(clip(v, maxText)); v != "" {
			parts = append(parts, v)
		}
	}
	src := strings.Join(parts, ". ") // separate sentences
	src = oneLine(linkRe.ReplaceAllString(linkTextRe.ReplaceAllString(src, " "), " "))
	if n := len(src); n >= lo && n <= hi && digitsRe.FindString(src) == src {
		return src
	}

	// Most numbers of a long mail are nowhere near a word that could announce them.
	near := words(anyWord, src)
	const window = codeContext * utf8.UTFMax

	best, bestCost, seen := "", 0, 0
	for _, m := range numberRe.FindAllStringIndex(src, 20*maxCandidates) {
		raw := src[m[0]:m[1]]
		code := sepRe.ReplaceAllString(raw, "")
		grouped := code != raw
		if len(code) < lo || len(code) > hi || (grouped && looksLikeNonCode(raw)) || partOfLongerNumber(src, m[0], m[1]) {
			continue
		}
		for len(near) > 0 && near[0].to < m[0]-window {
			near = near[1:]
		}
		if len(near) == 0 {
			break
		}
		if near[0].from > m[1]+window {
			continue
		}
		if seen++; seen > maxCandidates {
			break
		}
		cost, ok := codeCost(src, m[0], m[1], code, grouped)
		if !ok {
			continue
		}
		if len(code) == 6 {
			cost -= sixDigitBonus
		}
		if best == "" || cost < bestCost {
			best, bestCost = code, cost
		}
	}
	return best
}

// partOfLongerNumber recognises dates, decimals, times, phone numbers, prices and masked numbers.
func partOfLongerNumber(s string, from, to int) bool {
	digit := func(i int) bool { return i >= 0 && i < len(s) && s[i] >= '0' && s[i] <= '9' }
	prev, _ := utf8.DecodeLastRuneInString(s[:from])
	if strings.ContainsRune("*+$€£₫", prev) {
		return true
	}
	if from > 0 && strings.IndexByte("./,:-", s[from-1]) >= 0 && digit(from-2) {
		return true
	}
	if to < len(s) && strings.IndexByte("./,:-", s[to]) >= 0 && digit(to+1) {
		return true
	}
	rest := after(s, to, 12)
	if strings.HasPrefix(strings.TrimPrefix(rest, " "), "%") || strings.HasPrefix(strings.TrimPrefix(rest, " "), "₫") {
		return true
	}
	units := words(unitRe, rest)
	return len(units) > 0 && strings.Trim(rest[:units[0].from], " ") == ""
}

// codeCost says how far the number is from the word announcing it; ok is false if none does.
func codeCost(src string, from, to int, code string, grouped bool) (cost int, ok bool) {
	lead := before(src, from, codeContext)
	announcing := codeWord
	if grouped {
		announcing = strongWord
		if strings.HasSuffix(lead, " ") && len(lead) > 1 && lead[len(lead)-2] >= '0' && lead[len(lead)-2] <= '9' {
			return 0, false // "0912 345 678"
		}
		if t := after(src, to, 2); len(t) == 2 && (t[0] == ' ' || t[0] == '-') && t[1] >= '0' && t[1] <= '9' {
			return 0, false
		}
	}
	others := outside(words(otherWord, lead), words(ownAccount, lead))
	word, found := lastOutside(words(announcing, lead), others)
	// A word in an earlier sentence gives way to one next to the number.
	far := !found || sentenceRe.MatchString(lead[word.to:])
	if far && grouped { // "Your code is 482 913"
		w, ok := lastOutside(words(codeWord, lead), others)
		if ok && (saysRe.MatchString(lead[w.to:]) || (found && tightRe.MatchString(lead[w.to:]))) {
			word, found = w, true
		}
	}
	if far && !grouped {
		if a, ok := lastOutside(words(action, lead), words(notAction, lead)); ok && (!found || a.from > word.to) && hasWord(purpose, lead+code+after(src, to, trailContext)) {
			word, found = a, true
		}
	}
	if dubiousRe.MatchString(code) && !grouped && !(found && tightRe.MatchString(lead[word.to:])) {
		return 0, false
	}

	// In a later sentence only a number on its own is the code, not one in an address.
	alone := aloneRe.MatchString(lead)
	if found && sentenceRe.MatchString(lead[word.to:]) {
		if !alone || (len(code) < 6 && hasWord(place, after(src, to, 30))) {
			return 0, false
		}
		if n := len(others); n > 0 && sentenceRe.MatchString(lead[others[n-1].to:]) {
			others = nil
		}
	}

	// Another noun closer to this number (and not to the previous number) owns it, unless the
	// sentence says "your code for <noun> is N".
	own := 0
	if ds := digitsRe.FindAllStringIndex(lead, -1); len(ds) > 0 {
		own = ds[len(ds)-1][1]
	}
	if n := len(others); n > 0 && others[n-1].from >= own && (!found || others[n-1].to >= word.to) {
		if !found || sentenceRe.MatchString(lead[word.to:]) {
			return 0, false
		}
		if !copulaRe.MatchString(lead) {
			strong, isStrong := lastOutside(words(strongWord, lead), others)
			if !isStrong || sentenceRe.MatchString(lead[strong.to:]) || !strings.HasSuffix(strings.TrimRight(lead, " "), ":") {
				return 0, false
			}
		}
	}
	if found {
		cost = utf8.RuneCountInString(lead[word.to:])
		if sentenceRe.MatchString(lead[word.to:]) {
			cost += otherSentence
		}
	}

	// "482913 is your verification code"
	trail := after(src, to, trailContext)
	if end := sentenceRe.FindStringIndex(trail); end != nil {
		trail = trail[:end[0]]
	}
	if next := digitsRe.FindStringIndex(trail); next != nil {
		trail = trail[:next[0]]
	}
	others = words(otherWord, trail)
	if w := words(announcing, trail); len(w) > 0 && !dubiousRe.MatchString(code) {
		if first := w[0]; len(others) == 0 || first.to < others[0].from {
			if c := utf8.RuneCountInString(trail[:first.from]) + afterPenalty; !found || c < cost {
				cost, found = c, true
			}
		}
	}
	return cost, found
}

// outside returns the spans that are not part of one of the others.
func outside(spans, others []span) []span {
	var out []span
	for _, s := range spans {
		if _, ok := lastOutside([]span{s}, others); ok {
			out = append(out, s)
		}
	}
	return out
}

// lastOutside returns the last span that is not part of one of the others.
func lastOutside(spans, others []span) (span, bool) {
next:
	for i := len(spans) - 1; i >= 0; i-- {
		for _, o := range others {
			if spans[i].from >= o.from && spans[i].to <= o.to {
				continue next
			}
		}
		return spans[i], true
	}
	return span{}, false
}

// looksLikeNonCode recognises grouped dates, times, hotlines and prices.
func looksLikeNonCode(raw string) bool {
	if yearGroup.MatchString(raw) {
		return true
	}
	var nums []int
	for _, p := range sepRe.Split(raw, -1) {
		n, _ := strconv.Atoi(p) // 1 to 4 digits
		nums = append(nums, n)
	}
	if len(nums) >= 4 && len(raw) == 2*len(nums)-1 { // one digit per box
		return false
	}
	first, second, count := nums[0], nums[1], len(nums)
	switch {
	case first == 0 || nums[count-1] == 0: // price
		return true
	case count <= 3 && first >= 1 && first <= 31 && second >= 1 && second <= 12: // dd mm [yy]
		return true
	case count == 2 && first <= 23 && second <= 59: // HH MM
		return true
	case count == 2 && (first == 1800 || first == 1900): // hotline
		return true
	}
	return false
}
