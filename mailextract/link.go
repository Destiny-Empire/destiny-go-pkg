package mailextract

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Link is a sign-in, verification or password-reset link. URL is a bearer credential, returned
// verbatim apart from HTML entity decoding. It is always http(s) with a host.
type Link struct {
	URL   string `json:"url"`
	Kind  string `json:"kind"`  // "login", "verify", "reset" or "invite"
	Label string `json:"label"` // button text, "" for a bare URL

	// Strong: the label or the surrounding text says what the link is, not just its URL.
	Strong bool `json:"-"`
}

const (
	maxURL      = 4096
	loginKind   = 2 // index in kindWords
	linkContext = 120
	maxWraps    = 5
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
		{"invite", wordList(`(?:accept|view|open) (?:the |your |this )?(?:invitation|invite)|invited you|invited to|been invited|join (?:the |your |our |this )?(?:team|workspace|organi[sz]ation)|join (?:the |your )project|(?:chấp nhận|chap nhan) (?:lời mời|loi moi)|(?:đã mời|mời) bạn tham gia` + foreignInvite),
			regexp.MustCompile(`(?i)(?:type=invite|accept[-_/]?invit|/invitations?/)`)},
		{"reset", wordList(`reset|resetting|forgot|(?:change|new|set|choose|create)(?: your| a| my)?(?: new)? password|(?:đặt|dat)[- ](?:lại|lai)|(?:khôi|khoi)[- ](?:phục|phuc)|(?:quên|quen)[- ](?:mật|mat)|(?:đổi|doi) (?:mật khẩu|mat khau)` + foreignReset),
			regexp.MustCompile(`(?i)(?:^|[^a-z])(?:reset|forgot|recover)`)},
		{"login", wordList(`sign[- ]?in|signing in|log[- ]?in|logging in|magic[- ]?link|secure[- ]link|(?:đăng|dang)[- ](?:nhập|nhap)` + foreignLogin),
			regexp.MustCompile(`(?i)(?:^|[^a-z])(?:sign[-_]?in|log[-_]?in|magic|passwordless)`)},
		{"verify", wordList(`verify|verifying|verification|confirm|confirming|confirmation|activate|activating|activation|authenticate|authentication|authori[sz]e|auth|(?:xác|xac)[- ](?:minh|nhận|nhan|thực|thuc)|(?:kích|kich)[- ](?:hoạt|hoat)|validate|it was me|this was me|(?:complete|finish) (?:your |my )?(?:registration|signing up|sign[- ]?up)|(?:complete|finish) (?:creating |setting up )?(?:your|my) account|set ?up (?:your |my )?account|(?:unlock|claim) (?:your |my )?account|(?:hoàn tất|hoan tat) (?:đăng ký|dang ky)|(?:mở khóa|mở khoá|mo khoa) (?:tài khoản|tai khoan)|đúng là tôi` + foreignVerify),
			regexp.MustCompile(`(?i)(?:^|[^a-z])(?:verif|confirm|activat|authenticat|authori[sz]|o?auth2?(?:[^a-z0-9]|$))`)},
	}

	// Words of links that do something else, whatever verb comes with them.
	badWord = wordList(`(?:learn|read|find out) more|tìm hiểu thêm|xem thêm|unsubscribe|opt[- ]?out|preferences|deny|reject|decline|not me|từ chối|tu choi|deactivate|cancel|lock|report|appointment|attendance|attend|reservation|rsvp|meeting|interview|webinar|certificate|view it on github|invited you to (?:edit|view|comment)|reply to this email directly|view (?:issue|pull request)|review (?:your )?(?:log[- ]?in|sign[- ]?in|activity|devices?)|lịch hẹn|cuộc hẹn|lịch khám|tham dự|chứng chỉ|interests|discounts?|offers?|coupons?|vouchers?|giảm giá|giam gia|ưu đãi|uu dai|khuyến mãi|khuyen mai|orders?|booking|delivery|didn['’]?t|did not|not you|wasn['’]?t|let us know|trouble|(?:login|log[- ]in|sign[- ]?in) (?:help|support|issues?|problems?)` +
		`|đăng ký nhận|(?:huỷ|hủy|huy)(?: (?:đăng ký|dang ky))?|đơn hàng|don hang|nhận (?:được )?hàng|không phải|khong phai` + foreignBad)
	badPath = regexp.MustCompile(`(?i)(?:^|[^a-z])(?:unsubscribe|opt[-_]?out|preferences|settings|cancel|deactivate|delete|orders?|received|booking)|/search(?:/|$)|/(?:issues|pull|merge_requests|commit|discussions)/|/browse/[a-z0-9]+-[0-9]+|/(?:blog|help|support|articles?|docs|faq|news|learn|legal|privacy|terms)(?:/|$)`)
	// Labels that only make sense with the sentence before them.
	hereWord = wordList(`(?:click |tap |press )?(?:here|this link|the link)|(?:(?:nhấn|bấm|nhấp|click) )?(?:vào |tại )?(?:đây|liên kết này|link này)`)
	// Labels that say nothing by themselves, compared as a whole.
	genericLabel = wordList(`continue|get started|start|start now|open|open link|open the link|proceed|next|go|let['’]s go|click|click here|button|tiếp tục|tiep tuc|join|join now|join us now|create (?:your |an |my )?account|tạo tài khoản|tham gia|tham gia ngay|bắt đầu|bat dau|mở|mở link|tiếp theo` + foreignGeneric)

	safeLinks  = regexp.MustCompile(`(?i)^https?://(?:[a-z0-9-]+\.)?safelinks\.protection\.outlook\.com$`)
	googleHost = regexp.MustCompile(`(?i)^https?://www\.google\.(?:com|[a-z]{2}|com?\.[a-z]{2})$`)
	proofpoint = regexp.MustCompile(`(?i)^https://urldefense\.(?:proofpoint\.)?com$`)
	foldedURL  = regexp.MustCompile(`(?i)<https?://[^<>"' ]+>`)

	// What the mail says is done needs no link.
	doneWord   = wordList(`successful|successfully|success|thanks|thank you|enabled|changed|completed|was|is on|sale|payment|shipping|shipped|registration confirmation|new (?:sign[- ]?in|log[- ]?in|device)|đăng nhập mới|receipt|invoice|refund|subscription|thành công|thanh cong|đã|cảm ơn|cam on|thanh toán|thanh toan`)
	passwordRe = regexp.MustCompile(`(?i)password|passwort|mật khẩu|mat khau|contraseña|clave|senha|mot de passe|wachtwoord|парол|hasło|şifre|parola|kata sandi|lösenord|adgangskode|passord|heslo|密码|密碼|パスワード|비밀번호|รหัสผ่าน|كلمة المرور|סיסמ`)

	englishRe = regexp.MustCompile(`(?i)\b(?:the|a|an|your|you|is|are|and|how|why|we)\b`)
	askRe     = regexp.MustCompile(`(?i)\b(?:click|tap|press|button|link|below|please|use|follow|visit|open|need to|have to|must|to (?:verify|confirm|sign|log|reset|activate|finish|complete|join|accept|authenticate|set|change|create|choose|unlock)|invited you|been invited)\b`)

	joinRe = regexp.MustCompile(`(?i)^join `)

	badHost = regexp.MustCompile(`(?i)list-?manage`)
	// A login page, as linked from the header of every newsletter, signs nobody in.
	loginPage = regexp.MustCompile(`(?i)^/(?:[a-z]{2}(?:-[a-z]{2})?/)?(?:(?:accounts?|users?|auth|app)/)?(?:log[-_]?in|sign[-_]?in|dang-?nhap)(?:\.[a-z]{3,4})?/?$`)
)

// unwrap returns the link a mail filter has wrapped into its own: the tool or person that opens
// it must see where it really goes. "" when the wrapped address is not a web link.
func unwrap(raw string) string {
	for range maxWraps {
		host := webRe.FindString(raw)
		path, query, _ := strings.Cut(raw[len(host):], "?")
		values, _ := url.ParseQuery(query) // keeps what it can read
		inner := ""
		switch {
		case safeLinks.MatchString(host):
			inner = values.Get("url")
		case googleHost.MatchString(host) && path == "/url":
			if inner = values.Get("q"); inner == "" {
				inner = values.Get("url")
			}
		case proofpoint.MatchString(host) && strings.HasPrefix(path, "/v3/__"):
			var ok bool
			inner, _, ok = strings.Cut(raw[len(host)+len("/v3/__"):], "__;")
			if !ok || strings.Contains(inner, "*") { // "*" stands for characters kept elsewhere
				return raw
			}
		case proofpoint.MatchString(host) && path == "/v2/url":
			var err error
			if inner, err = url.PathUnescape(strings.NewReplacer("-", "%", "_", "/").Replace(values.Get("u"))); err != nil {
				return raw
			}
		default:
			return raw
		}
		if inner == "" {
			return raw
		}
		if !webRe.MatchString(inner) || !utf8.ValidString(inner) || strings.ContainsFunc(inner, unicode.IsControl) {
			return ""
		}
		raw = inner
	}
	return "" // nobody wraps a link this often
}

// isGeneric reports a label such as "Continue" or "Tiếp tục →".
func isGeneric(label string) bool {
	label = strings.TrimFunc(label, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsMark(r) })
	w := words(genericLabel, label)
	return len(w) == 1 && w[0] == span{0, len(label)}
}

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
func target(anchors []anchor, shown string) string {
	href := shown
	for _, a := range anchors {
		if a.label == shown {
			return a.href
		}
		if href == shown && strings.HasPrefix(a.label, shown) {
			href = a.href
		}
	}
	return href
}

// asks reports a sentence that tells the reader to act. Only English prose is judged: "How
// passkeys make sign-in easier" names an action without asking for it.
func asks(sentence string) bool {
	if !englishRe.MatchString(sentence) || askRe.MatchString(sentence) {
		return true
	}
	first := strings.TrimLeft(sentence, " ")
	for _, k := range kindWords {
		if w := words(k.re, first); len(w) > 0 && w[0].from == 0 {
			return true
		}
	}
	return false
}

// leadKind is what the text before a button that says nothing asks for: the last sentence that
// names an action, unless it reports one that is done.
func leadKind(lead, subject string) string {
	if hasWord(badWord, lead) {
		return ""
	}
	for lead != "" {
		sentence := lead
		if ends := sentenceRe.FindAllStringIndex(strings.TrimRight(lead, " "), -1); ends != nil {
			sentence = lead[ends[len(ends)-1][1]:]
		}
		if kind := nearestKind(sentence); kind != "" {
			if hasWord(doneWord, sentence) || !asks(sentence) || (kind == "reset" && !passwordRe.MatchString(lead+" "+subject)) {
				return ""
			}
			return kind
		}
		lead = strings.TrimRight(lead[:len(lead)-len(sentence)], " ")
	}
	return ""
}

const (
	enoughText = 80
	maxButton  = 40
)

func talksAboutSignIn(text string, anchors []anchor) bool {
	login := kindWords[loginKind].re
	rest, buttons := utf8.RuneCountInString(text), 0
	for _, a := range anchors {
		rest -= utf8.RuneCountInString(a.label)
		buttons += len(words(login, a.label))
	}
	return rest < enoughText || len(words(login, text)) > buttons
}

// Links returns the sign-in/verification links of a message, best first. Links that do what the
// subject announces win, then those whose label or surrounding text names the action, then those
// recognised by URL alone.
func Links(subject, htmlBody, text string) []Link {
	visibleText, anchors := parse(htmlBody, false)
	fromHTML := strings.TrimSpace(text) == ""
	if fromHTML {
		text = visibleText
	}
	text = foldedURL.ReplaceAllStringFunc(clip(text, maxText), func(m string) string { // wrapped at 76 columns
		return strings.NewReplacer("\r", "", "\n", "").Replace(m)
	})
	intent := kindOf(oneLine(clip(subject, maxSubject)))

	// Does the mail itself, not only its buttons, talk about signing in? Too little text to tell
	// counts as yes.
	signsIn := intent == "login" || intent == "verify" || talksAboutSignIn(visibleText, anchors)

	type ranked struct {
		Link
		score int
	}
	var found []ranked
	add := func(raw, label, kind string, score int) {
		if strings.HasPrefix(raw, "//") {
			raw = "https:" + raw
		}
		raw = unwrap(raw)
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
		if kind == "" && intent == "invite" && len(joinRe.FindString(a.label)) > 0 {
			kind = "invite"
		}
		// Every newsletter has a tracked "Log in" in its header or footer.
		if kind == "login" && !signsIn && kindOfURL(a.href) == "" {
			continue
		}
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
		label, isURL := a.label, webRe.MatchString(a.label)
		if isURL {
			label = ""
		}
		if a.form && kindOfURL(a.href) == "" && utf8.RuneCountInString(label) > maxButton {
			continue
		}
		score := 4
		if (kind == "" && !hasWord(hereWord, label) && isGeneric(label)) || label == "" {
			kind, score = leadKind(a.lead, subject), 3
			switch {
			case label == "" && !isURL && intent == "": // a logo or an icon
				kind = ""
			case label == "" && !isURL:
				score = 2
			case kind == "" && !isURL && tokenRe.MatchString(a.href) && kindOfURL(a.href) == "" && !hasWord(badWord, a.lead) && !hasWord(badWord, subject) && !hasWord(doneWord, subject):
				// "Hi Mai, [Get started]" under the subject "Verify your email"
				kind, score = intent, 1
			}
		}
		add(a.href, label, kind, score)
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
