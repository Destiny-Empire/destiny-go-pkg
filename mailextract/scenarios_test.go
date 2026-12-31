package mailextract

import "testing"

type codeCase struct{ name, subject, text, html, want string }

func runCodes(t *testing.T, cases []codeCase) {
	t.Helper()
	for _, c := range cases {
		if got := Detect(c.subject, c.text, c.html).Code; got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestLetterCodes(t *testing.T) {
	runCodes(t, []codeCase{
		{"steam", "Your Steam account: Access from new computer", "Dear gaben42,\n\nHere is the Steam Guard code you need to login to account gaben42:\n\n7MXP2\n\nThis email was generated because of a login attempt.", "", "7MXP2"},
		{"steam html", "Your Steam account", "", `<table><tr><td>Here is the Steam Guard code you need to login to account gaben42:</td></tr><tr><td><span style="font-size:24px">7MXP2</span></td></tr><tr><td>If this wasn't you</td></tr></table>`, "7MXP2"},
		{"steam login code letters only", "", "", `<h1>gaben42,</h1><p>Login Code</p><div>RKVTM</div><p>Request made from Hanoi</p>`, "RKVTM"},
		{"slack subject", "Slack confirmation code: 4F2-K9Q", "", "", "4F2-K9Q"},
		{"slack body", "Confirm your email", "", `<p>Your confirmation code is below — enter it in your open browser window and we'll help you get signed in.</p><div>XKD-WQP</div><p>If you didn't request this email, ignore it.</p>`, "XKD-WQP"},
		{"xai", "", "Your verification code is ABC-123.", "", "ABC-123"},
		{"linear", "Login code", "Your login code for Linear is: ybdrc-ktlnp\n\nThis code will only be valid for the next 5 minutes.", "", "ybdrc-ktlnp"},
		{"notion words", "Your temporary Notion login code", "", `<p>Copy and paste this temporary login code:</p><code>sunny-river-blue-moss</code><p>If you didn't try to login</p>`, "sunny-river-blue-moss"},
		{"lower case mixed", "", "Your X confirmation code is yfg3h2kp", "", "yfg3h2kp"},
		{"first", "AB12CD is your Acme verification code", "", "", "AB12CD"},
		{"use it to", "", "Use K7PX92 to sign in to Acme.", "", "K7PX92"},
		{"enter it to", "", "Enter K7PX92 to verify your email", "", "K7PX92"},
		{"for a purpose", "", "Your code for signing in to Acme is K7PX92", "", "K7PX92"},
		{"strong word, no colon", "", "OTP K7PX92 expires in 5 minutes", "", "K7PX92"},
		{"bold inline", "", "", `<p>Your security code is <strong>K7PX92</strong>.</p>`, "K7PX92"},
		{"quoted", "", `Your code: "K7PX92"`, "", "K7PX92"},
		{"four characters", "", "Your PIN is K7P2", "", "K7P2"},
		{"ten characters", "", "Verification code: K7PX92MQ4T", "", "K7PX92MQ4T"},
		{"three groups", "", "Your one-time code is ABCD-1234-EFGH", "", "ABCD-1234-EFGH"},
		{"mixed case", "", "Your verification code: kXwPqR", "", "kXwPqR"},
		{"one letter per box", "", "", `<p>Your verification code</p><table><tr><td>K</td><td>7</td><td>P</td><td>X</td><td>9</td><td>2</td></tr></table>`, "K7PX92"},
		{"vietnamese", "", "Mã xác minh của bạn là K7PX92. Không chia sẻ mã này.", "", "K7PX92"},
		{"vietnamese weak", "", "Mã của bạn: K7PX92", "", "K7PX92"},
		{"vietnamese own line", "", "Vui lòng nhập mã bên dưới để đăng nhập\n\nK7PX92\n\nTrân trọng", "", "K7PX92"},
		{"vietnamese without accents", "", "Ma xac nhan cua ban la K7PX92", "", "K7PX92"},
		{"temporary password", "", "Your temporary password is: Xk29Lm4q", "", "Xk29Lm4q"},
		{"vietnamese temporary password", "", "Mật khẩu tạm thời của bạn là Xk29Lm", "", "Xk29Lm"},
		{"code beats a reference number", "", "Your sign-in code is K7PX92. Reference 829104", "", "K7PX92"},
		{"digits stay first", "", "Your code is 829104. Device: SM-G991B", "", "829104"},
		{"google prefix stays off", "", "G-482913 is your Google verification code", "", "482913"},
		{"facebook prefix stays off", "", "Your confirmation code: FB-48291", "", "48291"},
	})
}

func TestLetterCodesNegative(t *testing.T) {
	runCodes(t, []codeCase{
		{"promo", "Use code SAVE20 for 20% off", "", "", ""},
		{"promo is", "", "Your code is SAVE20. Get 20% off your next order", "", ""},
		{"promo own line", "Sale", "", `<p>Use this code at checkout:</p><div>SAVE20</div>`, ""},
		{"promo vietnamese", "", "Mã giảm giá của bạn: SALE50", "", ""},
		{"promo vietnamese weak", "", "Nhập mã FREESHIP50 để được giảm 50k", "", ""},
		{"voucher own line", "", "Tặng bạn voucher 50K, nhập mã:\nSALE50\nÁp dụng đến 31/12", "", ""},
		{"gift card", "", "Your gift card code: ABCD-1234-EFGH", "", ""},
		{"referral", "", "Your referral code is ACME2026", "", ""},
		{"invite friends", "", "Share your invite code: ACME88 with friends", "", ""},
		{"order code", "", "Your order code is AB12345", "", ""},
		{"order vietnamese", "", "Mã đơn hàng: AB12345", "", ""},
		{"employee", "", "Mã nhân viên: NV12345", "", ""},
		{"flight", "", "Mã đặt chỗ: K7PX92. Chuyến bay VN1234", "", ""},
		{"tracking", "", "Tracking code: SPXVN0482913", "", ""},
		{"error", "", "Error code: E40012 while verifying your login", "", ""},
		{"postal", "", "Verify your address. Postal code: SW1A1AA", "", ""},
		{"below", "Your verification code", "Your code is below\nThanks,\nACME", "", ""},
		{"expired", "", "Your verification code is EXPIRED", "", ""},
		{"caps sentence", "", "YOUR VERIFICATION CODE IS BELOW. DO NOT SHARE IT", "", ""},
		{"caps vietnamese", "", "MÃ OTP: KHÔNG chia sẻ cho bất kỳ ai", "", ""},
		{"heading brand", "Verification code requested", "", `<h1>ACME</h1><p>Someone asked for a code to sign in.</p><div>ACME</div>`, ""},
		{"caps button", "", "", `<p>We sent a code to your phone.</p><a href="https://a.example/x">CONTINUE</a>`, ""},
		{"greeting", "Your verification code was sent", "", `<div>HELLO</div><p>We texted you.</p>`, ""},
		{"user name", "", "A login code was requested for user: gaben42", "", ""},
		{"device", "", "Login code requested. Device: SM-G991B", "", ""},
		{"device same sentence", "", "Verification code sent to device: SM991B", "", ""},
		{"duration", "", "Your verification code is valid for: 10minutes", "", ""},
		{"2fa", "", "Your authentication method is: 2FA", "", ""},
		{"article", "GPT4 is here", "Read how to write code: Python3 and HTML5", "", ""},
		{"code review", "", "Your code review is ready. Branch: feat12", "", ""},
		{"commit", "", "Deploy code: a1b2c3d succeeded", "", ""},
		{"wifi", "", "Meeting room B12A. Dress code: SMART", "", ""},
		{"tax id", "", "Mã số thuế: K7PX92", "", ""},
		{"hyphenated words", "", "Your verification code is time-sensitive", "", ""},
		{"hyphenated words 2", "", "Your one-time code is single-use-only", "", ""},
	})
}

// The same thing written with characters that only look different.
func TestUnusualDigits(t *testing.T) {
	runCodes(t, []codeCase{
		{"full width", "", "認証コード：４８２９１３", "", "482913"},
		{"arabic digits", "", "رمز التحقق الخاص بك هو ٤٨٢٩١٣", "", "482913"},
		{"persian digits", "", "کد تایید شما: ۴۸۲۹۱۳", "", "482913"},
		{"devanagari digits", "", "आपका ओटीपी ४८२९१३ है", "", "482913"},
		{"zero width characters", "", "Your code is 48\u200b29\u200b13", "", "482913"},
		{"soft hyphen", "", "Your code is 482\u00ad913", "", "482913"},
		{"en dash", "", "Your verification code is 482–913", "", "482913"},
		{"non-breaking hyphen", "", "Your verification code is 482\u2011913", "", "482913"},
		{"middle dot", "", "Your verification code is 482·913", "", "482913"},
		{"one digit each with hyphens", "", "Your verification code is 4-8-2-9-1-3", "", "482913"},
		{"boxes with bars", "", "Your verification code: 4 | 8 | 2 | 9 | 1 | 3", "", "482913"},
		{"filler before", "", "", `<div style="display:none">&#847;&zwnj;&nbsp;&#847;&zwnj;&nbsp;</div><p>Your code</p><p>482913</p>`, "482913"},
	})
}

func TestCodeLayouts(t *testing.T) {
	runCodes(t, []codeCase{
		{"own line after a noun", "", "Use this code to log in to your Acme customer account\n\n482913\n\nIt expires in 10 minutes", "", "482913"},
		{"own cell after a long text", "Login", "", `<p>We received a request to access your account. Enter this verification code to continue. For your security we never ask for it by phone, chat or any other channel, whatever the reason.</p><h2>482913</h2>`, "482913"},
		{"own line grouped", "", "Enter the code below for your order account\n\n482 913\n", "", "482913"},
		{"order on its own line", "", "We sent a code to your phone.\nOrder number\n48291377", "", ""},
		{"list of numbers", "", "Your code was sent by SMS\nInvoice\n829104\nTotal\n482913", "", ""},
		{"one digit per span", "", "", `<p>Your verification code:</p><span>4</span><span>8</span><span>2</span><span>9</span><span>1</span><span>3</span>`, "482913"},
		{"html source line breaks are not lines", "", "", "<p>Your order code\nis AB12345\nthank you</p>", ""},
	})
}

func TestCodesInOtherLanguages(t *testing.T) {
	runCodes(t, []codeCase{
		{"chinese", "", "您的验证码是482913，5分钟内有效。", "", "482913"},
		{"chinese traditional", "", "您的驗證碼為 482913", "", "482913"},
		{"chinese first", "", "482913 是您的验证码", "", "482913"},
		{"chinese brackets", "", "【支付宝】验证码：4829", "", "4829"},
		{"chinese dynamic", "", "动态密码 482913，请勿泄露", "", "482913"},
		{"chinese letters", "", "您的验证码是K7PX92", "", "K7PX92"},
		{"japanese", "", "認証コードは 482913 です。", "", "482913"},
		{"japanese confirm", "", "確認コード\n482913\n有効期限は10分です", "", "482913"},
		{"japanese one-time", "", "ワンタイムパスワード：482913", "", "482913"},
		{"korean", "", "인증번호는 482913 입니다.", "", "482913"},
		{"korean code", "", "인증 코드: 482913", "", "482913"},
		{"spanish", "", "Tu código de verificación es 482913", "", "482913"},
		{"spanish letters", "", "Tu código es K7PX92", "", "K7PX92"},
		{"portuguese", "", "Seu código de verificação é 482913", "", "482913"},
		{"french", "", "Votre code de vérification est : 482 913", "", "482913"},
		{"german", "", "Ihr Bestätigungscode lautet 482913", "", "482913"},
		{"german security", "", "Dein Sicherheitscode: 482913", "", "482913"},
		{"italian", "", "Il tuo codice di verifica è 482913", "", "482913"},
		{"dutch", "", "Je verificatiecode is 482913", "", "482913"},
		{"russian", "", "Ваш код подтверждения: 482913", "", "482913"},
		{"russian one-time", "", "Одноразовый пароль 482913", "", "482913"},
		{"ukrainian", "", "Ваш код підтвердження 482913", "", "482913"},
		{"polish", "", "Twój kod weryfikacyjny to 482913", "", "482913"},
		{"turkish", "", "Doğrulama kodunuz: 482913", "", "482913"},
		{"indonesian", "", "Kode verifikasi Anda adalah 482913", "", "482913"},
		{"malay", "", "Kod pengesahan anda ialah 482913", "", "482913"},
		{"thai", "", "รหัสยืนยันของคุณคือ 482913", "", "482913"},
		{"arabic", "", "رمز التحقق الخاص بك هو 482913", "", "482913"},
		{"hebrew", "", "קוד האימות שלך הוא 482913", "", "482913"},
		{"hindi", "", "आपका सत्यापन कोड 482913 है", "", "482913"},
		{"czech", "", "Váš ověřovací kód je 482913", "", "482913"},
		{"swedish", "", "Din verifieringskod är 482913", "", "482913"},
		{"danish", "", "Din bekræftelseskode er 482913", "", "482913"},
		{"finnish", "", "Vahvistuskoodisi on 482913", "", "482913"},
		{"hungarian", "", "Az ellenőrző kódja: 482913", "", "482913"},
		{"romanian", "", "Codul tău de verificare este 482913", "", "482913"},
		{"greek", "", "Ο κωδικός επαλήθευσης είναι 482913", "", "482913"},

		{"spanish postal", "", "Verifica tu dirección. Código postal: 28013", "", ""},
		{"spanish order", "", "Tu código de pedido es 482913", "", ""},
		{"spanish promo", "", "Código de descuento: AHORRA20", "", ""},
		{"german order", "", "Ihre Bestellnummer 482913 wurde bestätigt", "", ""},
		{"french order", "", "Votre commande 482913 est confirmée", "", ""},
		{"chinese order", "", "您的订单号 482913 已确认", "", ""},
		{"japanese order", "", "注文番号 482913 を確認しました", "", ""},
		{"korean order", "", "주문번호 482913 확인되었습니다", "", ""},
		{"russian order", "", "Ваш заказ 482913 подтверждён", "", ""},
		{"chinese postal", "", "邮政编码 100080", "", ""},
		{"cash on delivery", "", "Xác nhận đơn COD 250000", "", ""},
	})
}

func TestLetterCodeLength(t *testing.T) {
	const mail = "Your verification code is K7PX92"
	for n, want := range map[int]string{0: "K7PX92", 6: "K7PX92", 5: "", 8: ""} {
		if got := FindCode(n, "", mail, ""); got != want {
			t.Errorf("length %d: got %q, want %q", n, got, want)
		}
	}
	if got := FindCode(6, "", "Your code: 4F2-K9Q", ""); got != "4F2-K9Q" {
		t.Errorf("separators do not count: got %q", got)
	}
}

func TestPreviewCutInsideLetterCode(t *testing.T) {
	long := ""
	for len(long) < 170 {
		long += "word "
	}
	if d := DetectPreview("Acme", long+"Your verification code is K7PX"); d.Code != "" {
		t.Errorf("cut code returned: %q", d.Code)
	}
	if d := DetectPreview("Acme", long+"Your verification code is K7PX92 and mo"); d.Code != "K7PX92" {
		t.Errorf("got %q", d.Code)
	}
}

func TestLinkScenarios(t *testing.T) {
	a := func(url, label string) string { return `<a href="` + url + `">` + label + `</a> ` }
	const (
		u     = "https://a.example/r/AbCdEfGhIjKlMnOpQrSt"
		track = "https://u1.ct.sendgrid.net/ls/click?upn=u001.AbCdEfGhIjKlMnOpQrStUvWx"
	)
	for _, c := range []struct{ name, subject, text, html, url, kind string }{
		{"generic button after the sentence", "Welcome", "", "<p>Click the button below to verify your email address.</p>" + a(track, "Continue"), track, "verify"},
		{"generic button after two sentences", "Welcome", "", "<p>Click below to sign in to Acme. This link expires in 10 minutes.</p>" + a(track, "Continue"), track, "login"},
		{"generic button, subject only", "Verify your email", "", "<p>Hi Mai,</p>" + a(track, "Get started"), track, "verify"},
		{"vietnamese generic button", "", "", "<p>Bấm nút bên dưới để đặt lại mật khẩu.</p>" + a(track, "Tiếp tục"), track, "reset"},
		{"image without alt", "Verify your email", "", "<p>Please verify your email:</p>" + a(track, `<img src="b.png">`), track, "verify"},
		{"label is the url, text part is a stub", "", "View this mail in HTML", "<p>To verify your email open</p>" + a(u, "https://a.example/r/AbCd..."), u, "verify"},
		{"yes it was me", "New sign-in", "", a(u, "Yes, it was me") + a(u+"2", "No, secure my account"), u, "verify"},
		{"approve sign-in", "", "", a(u, "Approve sign-in") + a(u+"2", "Deny"), u, "login"},
		{"complete registration", "", "", a(u, "Complete registration"), u, "verify"},
		{"finish signing up", "", "", a(u, "Finish signing up"), u, "verify"},
		{"set up account", "", "", a(u, "Set up your account"), u, "verify"},
		{"unlock", "", "", a(u, "Unlock your account"), u, "verify"},
		{"complete registration vi", "", "", a(u, "Hoàn tất đăng ký"), u, "verify"},
		{"invitation", "Mai invited you to Acme", "", a(u, "Accept invitation"), u, "invite"},
		{"join", "", "", a(u, "Join your team"), u, "invite"},
		{"invitation vi", "", "", a(u, "Chấp nhận lời mời"), u, "invite"},
		{"supabase invite", "", "", a("https://p.supabase.co/auth/v1/verify?token=abc&type=invite", "Open"), "https://p.supabase.co/auth/v1/verify?token=abc&type=invite", "invite"},
		{"supabase magic link", "", "", a("https://p.supabase.co/auth/v1/verify?token=abc&type=magiclink", "Open"), "https://p.supabase.co/auth/v1/verify?token=abc&type=magiclink", "login"},
		{"supabase recovery", "", "", a("https://p.supabase.co/auth/v1/verify?token=abc&type=recovery", "Open"), "https://p.supabase.co/auth/v1/verify?token=abc&type=recovery", "reset"},
		{"firebase", "", "", a("https://p.firebaseapp.com/__/auth/action?mode=signIn&oobCode=abc", "Open"), "https://p.firebaseapp.com/__/auth/action?mode=signIn&oobCode=abc", "login"},
		{"safelinks", "", "", a("https://eur01.safelinks.protection.outlook.com/?url=https%3A%2F%2Fa.example%2Fverify%3Ft%3Dabc%2526x&amp;data=05%7C01&amp;reserved=0", "Verify email"), "https://a.example/verify?t=abc%26x", "verify"},
		{"google redirect", "", "", a("https://www.google.com/url?q=https://a.example/verify?t%3Dabc&amp;sa=D", "Verify email"), "https://a.example/verify?t=abc", "verify"},
		{"proofpoint", "", "", a("https://urldefense.com/v3/__https://a.example/verify?t=abc__;!!Ab!xyz$", "Verify email"), "https://a.example/verify?t=abc", "verify"},
		{"wrapped javascript", "", "", a("https://eur01.safelinks.protection.outlook.com/?url=javascript%3Aalert(1)", "Verify email"), "", ""},
		{"wrapped unsubscribe", "", "", a("https://eur01.safelinks.protection.outlook.com/?url=https%3A%2F%2Fa.example%2Funsubscribe%3Fu%3D1", "Confirm"), "", ""},
		{"look-alike wrapper host stays", "", "", a("https://safelinks.protection.outlook.com.evil.example/?url=https%3A%2F%2Fa.example%2Fverify", "Verify email"), "https://safelinks.protection.outlook.com.evil.example/?url=https%3A%2F%2Fa.example%2Fverify", "verify"},
		{"wrapped over two lines", "", "Sign in:\n<https://a.example/magic?token=abcdefghij\nklmnopqrstuvwxyz>\n", "", "https://a.example/magic?token=abcdefghijklmnopqrstuvwxyz", "login"},
		{"markdown", "", "[Sign in](https://a.example/m?t=1)", "", "https://a.example/m?t=1", "login"},
		{"image map", "", "", `<map><area href="` + u + `" alt="Verify email"></map>`, u, "verify"},
		{"form button", "", "", `<form action="` + u + `" method="get"><button>Verify email</button></form>`, u, "verify"},
		{"protocol-relative", "", "", a("//a.example/m?t=1", "Verify email"), "https://a.example/m?t=1", "verify"},
		{"spanish", "", "", a(u, "Iniciar sesión"), u, "login"},
		{"spanish verify", "", "", a(u, "Verificar correo"), u, "verify"},
		{"portuguese reset", "", "", a(u, "Redefinir senha"), u, "reset"},
		{"french", "", "", a(u, "Se connecter"), u, "login"},
		{"french reset", "", "", a(u, "Réinitialiser le mot de passe"), u, "reset"},
		{"german", "", "", a(u, "E-Mail bestätigen"), u, "verify"},
		{"german login", "", "", a(u, "Jetzt anmelden"), u, "login"},
		{"italian", "", "", a(u, "Accedi"), u, "login"},
		{"russian", "", "", a(u, "Подтвердить почту"), u, "verify"},
		{"russian login", "", "", a(u, "Войти"), u, "login"},
		{"polish", "", "", a(u, "Potwierdź adres e-mail"), u, "verify"},
		{"turkish", "", "", a(u, "Giriş yap"), u, "login"},
		{"indonesian", "", "", a(u, "Verifikasi email"), u, "verify"},
		{"chinese", "", "", a(u, "验证邮箱"), u, "verify"},
		{"chinese login", "", "", a(u, "点击登录"), u, "login"},
		{"chinese reset", "", "", a(u, "重置密码"), u, "reset"},
		{"japanese", "", "", a(u, "メールアドレスを確認する"), u, "verify"},
		{"japanese login", "", "", a(u, "ログイン"), u, "login"},
		{"korean", "", "", a(u, "이메일 인증하기"), u, "verify"},
		{"thai", "", "", a(u, "ยืนยันอีเมล"), u, "verify"},
		{"arabic", "", "", a(u, "تأكيد البريد الإلكتروني"), u, "verify"},

		{"generic button in a newsletter", "Weekly news", "", "<p>Our new phone is out.</p>" + a(track, "Continue"), "", ""},
		{"generic button after an order", "Order confirmation", "", "<p>Thanks for your order.</p>" + a(track, "Get started"), "", ""},
		{"generic second link", "Verify your email", "", a(u, "Verify email") + "<p>Follow us</p>" + a(track, "Open"), u, "verify"},
		{"not me", "New sign-in", "", a(u, "This wasn't me"), "", ""},
		{"deny", "", "", "<p>Someone tries to sign in.</p>" + a(u, "Deny"), "", ""},
		{"join webinar", "", "", a(u, "Join the webinar"), "", ""},
		{"join us", "", "", a(u, "Join us on Facebook"), "", ""},
		{"unsubscribe es", "", "", a(u, "Confirmar cancelar suscripción"), "", ""},
		{"unsubscribe de", "", "", a(u, "Vom Newsletter abmelden"), "", ""},
		{"unsubscribe zh", "", "", a(u, "确认退订"), "", ""},
		{"order zh", "", "", a(u, "确认订单"), "", ""},
		{"app scheme", "", "", a("acme://login?token=abc", "Sign in"), "", ""},
	} {
		var url, kind string
		if l := Detect(c.subject, c.text, c.html).Link; l != nil {
			url, kind = l.URL, l.Kind
		}
		if url != c.url || kind != c.kind {
			t.Errorf("%s: got %q %q, want %q %q", c.name, url, kind, c.url, c.kind)
		}
	}
}
