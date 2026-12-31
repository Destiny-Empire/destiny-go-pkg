package mailextract

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Every pattern below runs on oneLine text, so a plain space is the only white space.
var (
	linkTextRe = regexp.MustCompile(`(?i)\[[^\]]*(?:https?://|www\.)[^\]]*\]`)
	linkRe     = regexp.MustCompile(`(?i)\b(?:https?://|www\.)[^ ]+`)

	codeWord = regexp.MustCompile(`(?i)\b(?:otp|code|passcode|pin|one[- ]?time|(?:verification|security|login|sign[- ]?in|authentication|reset password|password reset) code)\b|mã|ma (?:xac|xác) minh|xác minh|xac minh|mật khẩu|mat khau`)
	action   = regexp.MustCompile(`(?i)\b(?:use|enter|input|copy|paste|submit)\b|nhập|nhap|dùng|dung|sử ?dụng|su ?dung`)
	purpose  = regexp.MustCompile(`(?i)\b(?:verify|login|sign[- ]?in|auth|authenticate|authentication|confirm)\b|xác ?minh|xac ?minh|đăng ?nhập|dang ?nhap`)

	digits    = map[int]*regexp.Regexp{0: regexp.MustCompile(`\b\d{4,8}\b`)}
	digitOnly = map[int]*regexp.Regexp{0: regexp.MustCompile(`^\d{4,8}$`)}

	// Codes written in groups: "482 913", "482-913".
	groupedRe = regexp.MustCompile(`\b\d{2,4}(?:[- ]\d{2,4}){1,3}\b`)
	sepRe     = regexp.MustCompile(`[- ]`)
	leadRe    = regexp.MustCompile(`\d[- ]$`)
	tailRe    = regexp.MustCompile(`^[- ]\d`)
	yearGroup = regexp.MustCompile(`(?:^|[- ])(?:19|20)\d{2}(?:[- ]|$)`)

	// The keyword nearest to a grouped number decides: strictWord accepts it, blockWord rejects it.
	// Expiry words are deliberately not in blockWord: they often sit next to real codes.
	strictWord = regexp.MustCompile(`(?i)(?:otp|passcode|one[- ]?time|verification|verify|confirmation|confirm|activation|activate|security[- ]code|login[- ]code|access[- ]code|sign[- ]?in[- ]code|authentication|authenticate|2fa|two[- ]factor|xác[- ]minh|xac[- ]minh|xác[- ]thực|xac[- ]thuc|xác[- ]nhận|xac[- ]nhan|kích[- ]hoạt|kich[- ]hoat|mã[- ]otp|ma[- ]otp|mã[- ]bảo[- ]mật|ma[- ]bao[- ]mat|mã[- ]đăng[- ]nhập|ma[- ]dang[- ]nhap|đăng[- ]nhập|dang[- ]nhap)`)
	blockWord  = regexp.MustCompile(`(?i)(?:order|đơn[- ]hàng|don[- ]hang|giảm[- ]giá|giam[- ]gia|discount|khuyến[- ]mãi|khuyen[- ]mai|voucher|coupon|invoice|hoá[- ]đơn|hóa[- ]đơn|hoa[- ]don|tổng|tong|total|amount|số[- ]tiền|so[- ]tien|thanh[- ]toán|thanh[- ]toan|payment|vnd|đồng|dong|tracking)`)
)

func init() {
	for n := 4; n <= 8; n++ {
		digits[n] = regexp.MustCompile(fmt.Sprintf(`\b\d{%d}\b`, n))
		digitOnly[n] = regexp.MustCompile(fmt.Sprintf(`^\d{%d}$`, n))
	}
}

// FindCode returns the code of a message, looking at the text part first and at the HTML part
// when the text has none (it is often just "view the HTML version"). See Code for length.
func FindCode(length int, subject, text, htmlBody string) string {
	if c := Code(length, subject, Text(text)); c != "" || htmlBody == "" {
		return c
	}
	return Code(length, subject, Text(htmlBody))
}

// Code returns the code in the given plain texts, "" if none. length 4..8 asks for exactly that
// many digits; 0 prefers 6 digits, then accepts 4 to 8.
func Code(length int, values ...string) string {
	if digits[length] == nil {
		return ""
	}
	src := clip(strings.Join(values, " "), maxText)
	src = oneLine(linkRe.ReplaceAllString(linkTextRe.ReplaceAllString(oneLine(src), " "), " "))
	if length == 0 {
		if c := find(6, src); c != "" {
			return c
		}
	}
	return find(length, src)
}

func find(n int, src string) string {
	for _, loc := range digits[n].FindAllStringIndex(src, maxCandidates) {
		code := src[loc[0]:loc[1]]
		lead, trail := around(src, loc[0], loc[1], 90, 90)
		if ctx := lead + code + trail; codeWord.MatchString(ctx) || (action.MatchString(ctx) && purpose.MatchString(ctx)) {
			return code
		}
	}
	if digitOnly[n].MatchString(src) {
		return src
	}
	if n == 0 {
		return findGrouped(4, 8, src)
	}
	return findGrouped(n, n, src)
}

func findGrouped(lo, hi int, src string) string {
	for _, loc := range groupedRe.FindAllStringIndex(src, maxCandidates) {
		raw := src[loc[0]:loc[1]]
		code := sepRe.ReplaceAllString(raw, "")
		if len(code) < lo || len(code) > hi || looksLikeNonCode(raw) {
			continue
		}
		// Part of a longer run (phone number, ID).
		if leadRe.MatchString(src[:loc[0]][max(0, loc[0]-2):]) || tailRe.MatchString(src[loc[1]:]) {
			continue
		}
		lead, trail := around(src, loc[0], loc[1], 90, 40)
		strict, block := lastStart(strictWord, lead), lastStart(blockWord, lead)
		if block >= 0 && block >= strict {
			continue
		}
		if strict >= 0 {
			return code
		}
		strict, block = firstStart(strictWord, trail), firstStart(blockWord, trail)
		if strict >= 0 && (block < 0 || strict < block) {
			return code
		}
	}
	return ""
}

// looksLikeNonCode recognises dates, times, hotlines and prices.
func looksLikeNonCode(raw string) bool {
	if yearGroup.MatchString(raw) {
		return true
	}
	var nums []int
	for _, p := range sepRe.Split(raw, -1) {
		n, _ := strconv.Atoi(p) // 2 to 4 digits
		nums = append(nums, n)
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

func lastStart(re *regexp.Regexp, s string) int {
	locs := re.FindAllStringIndex(s, -1)
	if len(locs) == 0 {
		return -1
	}
	return locs[len(locs)-1][0]
}

func firstStart(re *regexp.Regexp, s string) int {
	if loc := re.FindStringIndex(s); loc != nil {
		return loc[0]
	}
	return -1
}
