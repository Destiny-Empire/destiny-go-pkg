package mailextract

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	codeWords   = `otp|codes?|passcode|pin|one[- ]?time|2fa|mã|mật khẩu|mat khau|xác minh|xac minh|ma (?:otp|pin|xac nhan|xac minh|xac thuc|kich hoat|dang nhap|bao mat|cua ban)|(?:temporary|one[- ]time) password` + foreignCode
	strongWords = `otp|passcode|one[- ]?time|verification|verify|confirmation|confirm|activation|activate|(?:security|login|access|sign[- ]?in)[- ]code|authentication|authenticate|2fa|two[- ]factor|mã otp|ma otp|mã bảo mật|ma bao mat|(?:xác|xac)[- ](?:minh|thực|thuc|nhận|nhan)|(?:kích|kich)[- ](?:hoạt|hoat)|(?:đăng|dang)[- ](?:nhập|nhap)|(?:temporary|one[- ]time) password|mật khẩu tạm thời|mat khau tam thoi` + foreignStrong
	actionWords = `use|enter|input|copy|paste|submit|nhập|nhap|dùng|dung|sử dụng|su dung` + foreignAction
)

// Every pattern below runs on oneLine text, so a plain space is the only white space.
var (
	linkTextRe = regexp.MustCompile(`(?i)\[[^\]\n]*(?:https?://|www\.)[^\]\n]*\]`)
	linkRe     = regexp.MustCompile(`(?i)\b(?:https?://|www\.)[^ \n]+`)

	// 482913 | 482 913, 482-913 | 4 8 2 9 1 3, 4-8-2-9-1-3
	numberRe = regexp.MustCompile(`\b(?:\d{2,4}(?:[- ]\d{2,4}){1,3}|\d(?:[- ]\d){3,7}|\d+)\b`)
	digitsRe = regexp.MustCompile(`\d+`)
	sepRe    = regexp.MustCompile(`[- ]`)

	// Words that announce a code.
	codeWord = wordList(codeWords)
	// Words specific enough to accept digits written in groups, or a code "for your order".
	strongWord = wordList(strongWords)
	// Nouns whose number is not a code. The compounds hide the "code"/"mã" inside them.
	otherWord = wordList(`(?:ref|reference|order|booking|tracking|promo|promotion|discount|coupon|voucher|gift|zip|postal|area|country|product|transaction|invoice|tax|error|customer|ticket|pick-?up|collection|gate|door|exit|locker|redemption|parking|staff|approval) (?:codes?|pin|number|no)` +
		`|(?:mã|ma) (?:số thuế|so thue|đơn|don|đơn hàng|don hang|vận đơn|van don|giao dịch|giao dich|giảm giá|giam gia|khuyến mãi|khuyen mai|đặt chỗ|dat cho|yêu cầu|yeu cau|khách hàng|khach hang|vé|ve|sản phẩm|san pham|bưu chính|buu chinh|tham chiếu|tham chieu|nhận hàng|nhan hang|tra cứu|tra cuu|lấy hàng|lay hang|hóa đơn|hoá đơn|hoa don)` +
		`|orders?|đơn|đơn hàng|don hang|vận đơn|van don|invoice|(?:hoá|hóa|hoa) (?:đơn|don)|receipt|booking|reservation|ticket|vé|case|request|yêu cầu|yeu cau|ref|reference|tracking|transaction|giao dịch|giao dich|payment|thanh toán|thanh toan|accounts?|ending|last (?:four|4)|đuôi|card|thẻ|tài khoản|tai khoan|customer|amount|total|số tiền|so tien|tổng|tong|discount|voucher|coupon|giảm giá|giam gia|khuyến mãi|khuyen mai|hotline|tổng đài|tong dai|phone|tel|call|gọi|điện thoại|dien thoai|id|ltd|inc|llc|jsc|street|suite|avenue|copyright|(?:po )?box|line|issue|bug|pull request|port` + foreignOther)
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
	saysRe     = regexp.MustCompile(`(?i)^(?: (?:của|cua) (?:bạn|ban))?(?: (?:is|là|la|es|é|est|ist|lautet|è|jest|är|este|είναι|adalah|ialah|是|为|為|は|는|은)|:)[ :"'(<-]*$`)
	copulaRe   = regexp.MustCompile(`(?i) (?:is|là|la)[ :"'(<]*$`)
	tightRe    = regexp.MustCompile(`(?i)^(?: (?:của|cua) (?:bạn|ban))?(?: (?:is|là|la))?[ :"'(<-]*$`)
	unitRe     = wordList(`vnd|vnđ|đ|đồng|dong|usd|eur|k|phút|phut|giờ|ngày|minutes?|hours?|days?|điểm|points?` + foreignUnits)

	// Years, yyyymmdd dates and Vietnamese hotlines: codes only when right after the word.
	dubiousRe = regexp.MustCompile(`^(?:(?:19|20)\d{2}(?:(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01]))?|1[89]00(?:\d{4})?)$`)
	yearGroup = regexp.MustCompile(`(?:^|[- ])(?:19|20)\d{2}(?:[- ]|$)`)
)

const (
	maxDigits     = 8
	maxCode       = 12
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
	body, _ := parse(text, true)
	if c := Code(length, subject, body); c != "" || htmlBody == "" {
		return c
	}
	body, _ = parse(htmlBody, false)
	return Code(length, subject, body)
}

// Code returns the code in the given plain texts, "" if none. A line break in them is one the
// reader sees. length 4 to 12 asks for exactly that many characters, separators not counted; 0
// accepts 4 to 8 digits, or 4 to 12 characters with letters among them. The candidate closest to
// a word that announces a code wins, with a small preference for 6 digits.
func Code(length int, values ...string) string {
	if length != 0 && (length < 4 || length > maxCode) {
		return ""
	}
	context := clip(strings.Join(values, " "), maxText)
	var parts, broken, blocks []string
	for _, v := range values {
		v = notSignIn(v, context)
		v = linkRe.ReplaceAllString(linkTextRe.ReplaceAllString(lines(fold(clip(v, maxText))), " "), " ")
		if v = lines(v); v != "" {
			blocks = append(blocks, strings.Split(v, "\n")...)
			parts = append(parts, strings.ReplaceAll(v, "\n", " "))
			broken = append(broken, v)
		}
	}
	src := strings.Join(parts, ". ") // separate sentences
	if n := len(src); n >= 4 && n <= maxDigits && (length == 0 || n == length) && digitsRe.FindString(src) == src {
		return src
	}
	best := digitCode(length, src, breakBeforeAddress(strings.Join(broken, ". ")))
	for _, c := range []candidate{lineCode(length, blocks), letterCode(length, blocks)} {
		if c.code != "" && (best.code == "" || c.cost < best.cost) {
			best = c
		}
	}
	return best.code
}

var (
	meetingRe = regexp.MustCompile(`(?i)\b(?:meeting|webinar) id\b|id cuộc họp|会议号|ミーティング ?id`)
	travelRe  = regexp.MustCompile(`(?i)\b(?:flight|itinerary|boarding pass|airline|hotel|reservation|appointment|check-in|check-out)\b|chuyến bay|khách sạn|đặt phòng|航班|フライト`)
	cardRe    = regexp.MustCompile(`(?i)\b(?:card ending|receipt|merchant|amount paid)\b`)

	presaleRe = regexp.MustCompile(`(?i)\bpre-?sale\b`)

	accessWord  = regexp.MustCompile(`(?i)\baccess code\b`)
	meetingWord = regexp.MustCompile(`(?i)\b(?:passcode|password|pin)\b|mật mã|mật khẩu|密码|パスコード`)
	travelWord  = regexp.MustCompile(`(?i)\b(?:confirmation (?:code|number)|pin(?: code)?)\b|mã xác nhận`)
	cardWord    = regexp.MustCompile(`(?i)\bauthori[sz]ation code\b`)
)

// notSignIn renames words that mean something else in this kind of mail: the passcode of a
// meeting, the confirmation code of a flight, the authorization code of a card payment,
// the access code of a ticket presale.
func notSignIn(s, mail string) string {
	for _, k := range []struct{ kind, word *regexp.Regexp }{{meetingRe, meetingWord}, {travelRe, travelWord}, {cardRe, cardWord}, {presaleRe, accessWord}} {
		if k.word.MatchString(s) && k.kind.MatchString(mail) {
			s = k.word.ReplaceAllString(s, "reference number")
		}
	}
	return s
}

// candidate is a possible code; the lowest cost wins.
type candidate struct {
	code string
	cost int
}

// digitCode looks for digits near a word that announces a code. broken is src with its line
// breaks, at the same positions: a number never continues on the next line.
func digitCode(length int, src, broken string) candidate {
	lo, hi := length, length
	if length == 0 {
		lo, hi = 4, maxDigits
	}
	// Most numbers of a long mail are nowhere near a word that could announce them.
	near := words(anyWord, src)
	const window = codeContext * utf8.UTFMax

	best, seen := candidate{}, 0
	for _, m := range numberRe.FindAllStringIndex(broken, 20*maxCandidates) {
		raw := src[m[0]:m[1]]
		code := sepRe.ReplaceAllString(raw, "")
		grouped := code != raw
		if len(code) < lo || len(code) > hi || (grouped && looksLikeNonCode(raw)) || partOfLongerNumber(broken, m[0], m[1]) || partOfLetterCode(broken, m[0], m[1]) || partOfKey(broken, m[0], m[1]) || opensAddress(broken, m[0], m[1]) {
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
		cost, ok := codeCost(src, broken, m[0], m[1], code, grouped)
		if !ok {
			continue
		}
		if len(code) == 6 {
			cost -= sixDigitBonus
		}
		if best.code == "" || cost < best.cost {
			best = candidate{code, cost}
		}
	}
	return best
}

var (
	addressRe = regexp.MustCompile(`^,? [\p{Lu}\p{Lo}]`)
	saysEndRe = regexp.MustCompile(`(?i)(?:(?:^| )(?:is|are|là|la|es|é|est|ist|lautet|è|jest|är|este|είναι|adalah|ialah)|:|是|为|為|は|는|은)$`)
	proseRe   = regexp.MustCompile(`^ (?:[a-hj-z]|i[a-eg-rt-z])[a-z]+`) // "1024 claps", not "829104 is" or "829104 if"
	keyRe     = regexp.MustCompile(`(?:[A-Za-z]{2,}-|#)$`)
)

// opensAddress: "700000 TP. Hồ Chí Minh" on a line of its own, with no "code is:" right above.
func opensAddress(broken string, from, to int) bool {
	if from == 0 || broken[from-1] != '\n' || !addressRe.MatchString(after(broken, to, 3)) {
		return false
	}
	line, _, _ := strings.Cut(after(broken, to, 2*codeContext), "\n")
	return !saysEndRe.MatchString(broken[max(0, from-20):from-1]) && !hasWord(codeWord, line)
}

var sentToRe = regexp.MustCompile(`(?i)\b(?:sent|send|texted)\b[^.]* to(?: (?:your|this|the|my)(?: [a-z]+){1,3})?[ :]*$|(?:gửi|gui)(?: [^ .]+){0,6} (?:tới|đến|toi|den)(?: số[^.\d]{0,20})?[ :]*$`)

// sentToPhone: "we sent your code to 555 0142".
func sentToPhone(lead, code string) bool {
	return len(code) >= 7 && sentToRe.MatchString(lead)
}

// breakBeforeAddress restores the line break that a preview lost in "your code is 927 401 52 Some
// Street": groups of one size are the code, the odd one starts an address.
func breakBeforeAddress(broken string) string {
	var out []byte
	for _, m := range numberRe.FindAllStringIndex(broken, 20*maxCandidates) {
		groups := strings.Split(broken[m[0]:m[1]], " ")
		if len(groups) < 2 || !addressRe.MatchString(after(broken, m[1], 3)) || !saysEndRe.MatchString(strings.TrimRight(before(broken, m[0], 20), " ")) {
			continue
		}
		same := 1
		for same < len(groups) && len(groups[same]) == len(groups[0]) {
			same++
		}
		for same > 1 && same*len(groups[0]) > maxDigits {
			same--
		}
		if n := same * len(groups[0]); same < len(groups) && n >= 4 && n <= maxDigits {
			if out == nil {
				out = []byte(broken)
			}
			out[m[0]+n+same-1] = '\n'
		}
	}
	if out == nil {
		return broken
	}
	return string(out)
}

// partOfKey: the "4821" of an issue "ENG-4821", unless it is announced ("code: FB-4821").
func partOfKey(broken string, from, to int) bool {
	key := keyRe.FindString(broken[max(0, from-24):from])
	if key == "" || hasWord(codeWord, key) {
		return false
	}
	lead := strings.TrimRight(before(broken, from-len(key), codeContext), ` "'(<*[`)
	return !saysEndRe.MatchString(lead) && !isYoursRe.MatchString(after(broken, to, 20))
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
func codeCost(src, broken string, from, to int, code string, grouped bool) (cost int, ok bool) {
	lead := before(src, from, codeContext)
	announcing := codeWord
	if grouped {
		announcing = strongWord
		if b := broken[:from]; strings.HasSuffix(b, " ") && len(b) > 1 && b[len(b)-2] >= '0' && b[len(b)-2] <= '9' {
			return 0, false // "0912 345 678"
		}
		if t := after(broken, to, 2); len(t) == 2 && (t[0] == ' ' || t[0] == '-') && t[1] >= '0' && t[1] <= '9' {
			return 0, false
		}
	}
	if sentToPhone(lead, code) {
		return 0, false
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

	// "your code is K7PX92 119021 Москва": the code stands in between.
	if found && !saysEndRe.MatchString(strings.TrimRight(lead, ` "'(<*[`)) {
		for _, t := range tokens(lead[word.to:], 0) {
			if t.shape == random {
				return 0, false
			}
		}
	}

	if !hasWord(strongWord, lead) && isOffer(lead[word.to:]+code+after(src, to, trailContext)) {
		return 0, false // "use code 482910 to save $10"
	}

	// In a later sentence only a number on its own is the code, not one in an address.
	alone := aloneRe.MatchString(lead)
	if found && sentenceRe.MatchString(lead[word.to:]) {
		if !alone || proseRe.MatchString(after(broken, to, 20)) || (len(code) < 6 && hasWord(place, after(src, to, 30))) {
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
