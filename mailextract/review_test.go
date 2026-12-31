package mailextract

import "testing"

// Found by reviewers who wrote their own mails.
func TestReviewedCodes(t *testing.T) {
	const p = "</p><p>"
	runCodes(t, []codeCase{
		{"address below a grouped code", "", "", "<p>Mã OTP: <b>927 401</b>" + p + "52 Út Tịch, Phường 4</p>", "927401"},
		{"street below a grouped code", "", "", "<p>Your verification code is <b>604 118</b>" + p + "25 King St, London</p>", "604118"},
		{"street below four digits", "", "", "<p>Your verification code is" + p + "4821" + p + "548 Market St, San Francisco</p>", "4821"},
		{"street below four digits 2", "", "", "<p>Your verification code is" + p + "4821" + p + "1600 Amphitheatre Parkway</p>", "4821"},
		{"minutes below", "", "", "<p>Your verification code is 482 913" + p + "10 minutes until it expires</p>", "482913"},
		{"year below", "", "", "<p>Your verification code: 4821" + p + "2026 Acme Inc</p>", "4821"},

		{"sentence ends in email address", "", "", "<p>Use the following code to validate your email address." + p + "BHG-7K2</p>", "BHG-7K2"},
		{"sentence ends in email", "", "", "<p>Enter this code to verify your email" + p + "BHG7K2</p>", "BHG7K2"},
		{"sentence ends in device", "", "", "<p>Use the code below to sign in on your new device." + p + "K7PX92</p>", "K7PX92"},
		{"sentence ends in device, digits", "", "", "<p>Use the code below to sign in on your new device." + p + "482 913</p>", "482913"},
		{"verify your email address:", "", "Use this code to verify your email address: K7PX92", "", "K7PX92"},
		{"verify email vi", "", "Nhập mã này để xác minh email: K7PX92", "", "K7PX92"},
		{"first in the subject", "BHG-7K2 xAI confirmation code", "", "", "BHG-7K2"},
		{"first in the subject, dash", "K7PX92 - Acme verification code", "", "", "K7PX92"},
		{"letters above an address", "", "", "<p>Your verification code is" + p + "BHG-7K2" + p + "1600 Amphitheatre Parkway</p>", "BHG-7K2"},
		{"letters above a postcode", "", "", "<p>Your verification code is:" + p + "BHG-7K2" + p + "119021 Москва</p>", "BHG-7K2"},
		{"letters in two groups", "", "", "<p>Your verification code is:" + p + "J2K 8PL</p>", "J2K8PL"},
		{"capitals under a title", "", "", "<p>Your sign-in code for Acme" + p + "XKD-WQP</p>", "XKD-WQP"},
		{"capitals under a title fr", "", "", "<p>Votre code de connexion" + p + "XKD-WQP</p>", "XKD-WQP"},

		{"button above a postcode ru", "", "", "<p>Сбросить пароль" + p + "119021 Москва</p>", ""},
		{"button above a postcode vi", "", "", "<p>Xác minh email" + p + "700000 TP. Hồ Chí Minh</p>", ""},
		{"button above a postcode pt", "", "", "<p>Redefinir senha" + p + "04543011 São Paulo</p>", ""},
		{"warning above a postcode", "", "", "<p>Never share your PIN." + p + "10115 Berlin</p>", ""},
		{"one time above a postcode", "", "", "<p>This link can be used one time." + p + "10115 Berlin</p>", ""},
		{"zoom", "Zoom meeting invitation", "Join Zoom Meeting\nMeeting ID: 849 2011 7382\nPasscode: 482913", "", ""},
		{"teams", "", "Microsoft Teams\nMeeting ID: 293 847 112 45\nPasscode: qH7kZ2", "", ""},
		{"pickup", "", "Your pickup code is 482913", "", ""},
		{"pickup vi", "", "Mã nhận hàng của bạn là 482913", "", ""},
		{"pickup ru", "", "Код получения: 4821", "", ""},
		{"flight", "Your trip", "Confirmation code: QXR7ZP\nFlight UA 837 SFO-NRT", "", ""},
		{"hotel", "Your hotel reservation", "Confirmation number: 4829103377\nPIN code: 4821", "", ""},
		{"card receipt", "Receipt", "Visa card ending in 4821\nAuthorization code: 048213", "", ""},
		{"gate", "", "Gate code 4821", "", ""},
		{"exit", "", "Process failed. Exit code 48210.", "", ""},
		{"issue key", "ENG-4821 Fix verification code expiry", "", "", ""},
		{"issue key 2", "[JIRA] (AUTH-48210) Login code not received", "", "", ""},
		{"article", "", "Stop using 6-digit codes. 1024 claps", "", ""},
		{"line number", "", "The code is at line 1048 in auth.go.", "", ""},
		{"free shipping", "Mã ưu đãi cho bạn", "Mã của bạn:\nFREESHIP88\nMiễn phí vận chuyển", "", ""},
		{"shop", "", "Your code:\nWINTER26\nShop the collection", "", ""},
		{"save money", "", "Use code 482910 to save $10 on your next ride.", "", ""},
		{"credits", "", "Your code is K7PX92QW. Redeem it at acme.example for $50 credits.", "", ""},
		{"webinar", "", "Webinar ID: 849 2011 7382\nPasscode: 482913", "", ""},
		{"pull request number", "[acme/api] fix: verify email code on login (PR #48210)", "", "", ""},
		{"code with a number sign", "", "Your verification code: #482913", "", "482913"},
		{"appointment", "Appointment confirmed", "Your appointment is confirmed. Confirmation code: AB4821.", "", ""},
		{"russian, for signing in", "", "Ваш код для входа\n482 913", "", "482913"},
		{"phone number", "", "We sent your code to 9123 4567", "", ""},
		{"phone number 2", "", "We texted your code to 555-0142", "", ""},
		{"opening hours", "", "Verification desk hours: 1300–1730 daily", "", ""},
		{"opening hours after code", "", "Get your code at the desk: 1300–1730", "", ""},
		{"booking", "", "Your confirmation code is HMABCD1234. Check-in after 15:00", "", ""},
		{"welcome offer", "", "Your code: WELCOME10", "", ""},
		{"black friday", "", "Your code:\nBF2026\nEnds Sunday", "", ""},
		{"lookup code", "", "Xác nhận thanh toán thành công, mã tra cứu: AB12CD34", "", ""},
		{"never share", "", "Never share your OTP: BANK123 will never ask", "", ""},
		{"payment code id", "", "Kode pembayaran: 48291377", "", ""},
		{"cargo tr", "", "Kargo takip kodu 482913", "", ""},
		{"product it", "", "Codice prodotto 482913", "", ""},
		{"password changed pt", "", "Sua senha foi alterada com sucesso. Protocolo: 48291377", "", ""},
		{"clave", "", "La clave del éxito en 2026: 10000 clientes", "", ""},
		{"clave as a code", "", "Su clave dinámica es 482913", "", "482913"},
		{"us phone", "", "We sent your verification code to 555 0142.", "", ""},
		{"phone on its line", "", "Code sent to:\n9123 4567\nIf not you, call us", "", ""},
		{"phone on its line 2", "", "We sent your code to this number:\n91234567", "", ""},
		{"eight digits we sent", "", "The code we sent you is 48291377", "", "48291377"},
		{"brand prefix", "", "Your code is META-4829", "", "4829"},
		{"brand prefix first", "", "GRAB-4829 is your verification code", "", "4829"},
		{"parcel pl", "Zamówienie", "Kod odbioru: 482913 paczkomat WAW12A", "", ""},
		{"presale", "Concert", "Your access code: K7PX92 for the presale", "", ""},
		{"game codes", "", "Redeem code GENSHINGIFT for 100 gems. Another code: 7KX2QP9MZT8F", "", ""},
	})
}

// A preview has lost its line breaks: what follows the code runs into it.
func TestFlatPreview(t *testing.T) {
	runCodes(t, []codeCase{
		{"grouped, then a street", "", "Mã OTP: 927 401 52 Phố Thử, Phường 4", "", "927401"},
		{"grouped, then a long street number", "", "Your verification code is 604 118 1600 Test Street", "", "604118"},
		{"four digits, then a street", "", "Your verification code is 4821 548 Market St", "", "4821"},
		{"steam, then a street", "", "Here is the Steam Guard code you need to login: 7MXP2 1600 Test Street", "", "7MXP2"},
		{"letters, then a postcode", "", "Your verification code is K7PX92 119021 Москва", "", "K7PX92"},
		{"two groups of four", "", "Your verification code is 1234 5678", "", "12345678"},
		{"three and three, then a street", "", "Enter this verification code to continue: 903 226 548 Market Street", "", "903226"},
		{"po box", "", "Here is the code you need to access your account: RVTGK If this was not you, write to PO Box 1688 Bellevue", "", ""},
		{"phone number", "", "Your code is ready, call 0912 345 678 to verify", "", ""},
		{"account token first", "", "Your code for AB12CD34 is 482913", "", "482913"},
	})
	if got := Lines("", "<p>Code</p><p>482\n913</p>"); got != "Code\n482 913" {
		t.Errorf("Lines: %q", got)
	}
	if got := Lines("a\n\n b", "<p>x</p>"); got != "a\nb" {
		t.Errorf("Lines: %q", got)
	}
}

func TestReviewedLinks(t *testing.T) {
	a := func(url, label string) string { return `<a href="` + url + `">` + label + `</a> ` }
	const (
		u     = "https://a.example/r/AbCdEfGhIjKlMnOpQrSt"
		track = "https://u1.ct.sendgrid.net/ls/click?upn=u001.AbCdEfGhIjKlMnOpQrStUvWx"
		story = "<p>Our autumn collection has landed, with forty new styles for the whole family and a few surprises.</p>"
	)
	for _, c := range []struct{ name, subject, text, html, url, kind string }{
		{"github issue", "[acme/api] Login page broken (#99)", "The login page fails.\n\nReply to this email directly or view it on GitHub <https://github.com/acme/api/issues/99#issuecomment-1234567890123>", "", "", ""},
		{"github pull request", "", "View it on GitHub: https://github.com/acme/auth/pull/99", "", "", ""},
		{"jira", "", "", a("https://acme.atlassian.net/browse/AUTH-48210", "View issue"), "", ""},
		{"tracked footer login", "Autumn is here", "", story + a(track, "Shop now") + a(track+"2", "Log in"), "", ""},
		{"tracked login with a reason", "Autumn is here", "", story + "<p>Use this button to sign in:</p>" + a(track, "Log in"), track, "login"},
		{"review login", "New login", "", a(u, "Review login"), "", ""},
		{"appointment", "", "", a(u, "Confirm appointment"), "", ""},
		{"attendance", "", "", a(u, "Confirm attendance"), "", ""},
		{"certificate", "", "", a("https://coursera.example/verify/ABCDEFGH12345678", "View certificate"), "", ""},
		{"shared document", "Document shared with you", "", "<p>Mai has invited you to edit the following document</p>" + a("https://docs.google.example/document/d/1/edit?usp=sharing", "Open"), "", ""},
		{"logo before the button", "Reset your password", "", "<div>Reset your password</div>" + a(track+"1", `<img src="l.png">`) + "<p>Hi</p>" + a(track, "Reset password"), track, "reset"},
		{"tour before the button", "Welcome", "", "<p>Welcome, please confirm your email. First take the tour</p>" + a(track+"1", "Get started") + a(track, "Confirm email"), track, "verify"},
		{"icon after a receipt", "Your receipt", "", "<p>You can sign in to see your receipt.</p>" + a(track, `<img src="fb.png">`), "", ""},
		{"warning before the button", "", "", "<p>Didn't sign up? Ignore this mail.</p>" + a("https://a.example/verify?t=abc", "Continue"), "https://a.example/verify?t=abc", "verify"},
		{"trouble with the button", "", "", "<p>If you have trouble with the button, copy this:</p>" + a("https://a.example/reset/abc1", "https://a.example/reset/abc1"), "https://a.example/reset/abc1", "reset"},
		{"signed up, now confirm", "Welcome", "", "<p>Thanks for signing up! Please confirm your email:</p>" + a(track, "Continue"), track, "verify"},
		{"payment", "Payment confirmation", "", a(track, "Continue"), "", ""},
		{"shipping", "Shipping confirmation", "", a(track, "Open"), "", ""},
		{"reset done", "Your password reset was successful", "", a(track, "Continue"), "", ""},
		{"two-factor on", "Two-factor authentication is on", "", a(track, "Get started"), "", ""},
		{"already verified", "Thanks for verifying your email", "", a(track, "Get started"), "", ""},
		{"private sale", "You have been invited to a private sale", "", a(track, "Continue"), "", ""},
		{"forgot in prose", "", "", "<p>Why we forgot how to sleep.</p>" + a(track, "Next"), "", ""},
		{"contact pt", "", "", a(u, "Entrar em contato"), "", ""},
		{"offer es", "", "", a(u, "Acceder a la oferta"), "", ""},
		{"newsletter de", "", "", a(u, "Zum Newsletter anmelden"), "", ""},
		{"inbox id", "", "", a(u, "Lihat pesan masuk"), "", ""},
		{"discount es", "", "", a(u, "Activar mi descuento"), "", ""},
		{"attendance es", "", "", a(u, "Confirmar asistencia"), "", ""},
		{"coupon zh", "", "", a(u, "立即激活优惠券"), "", ""},
		{"search form", "", "", `<form action="https://a.example/search?src=AbCdEfGhIjKlMnOpQrSt">Sign in to save searches and get alerts for new results <button>Go</button></form>`, "", ""},
		{"preferences form", "", "", `<form action="` + u + `">Confirm your interests <button>Save</button></form>`, "", ""},
		{"header injection", "", "", a("https://www.google.com/url?q=https://a.example/verify%0d%0aX-Evil:1", "Verify email"), "", ""},
		{"look-alike google", "", "", a("https://www.google.zip/url?q=https://a.example/verify?t=1", "Verify email"), "https://www.google.zip/url?q=https://a.example/verify?t=1", "verify"},
		{"sign-in alert", "New sign-in to your account", "", "<p>Windows, Hanoi.</p>" + a(track, "Go"), "", ""},
		{"registered", "Registration confirmation: Go Conf", "", "<p>See you there.</p>" + a(track, "Get started"), "", ""},
		{"story about sign-in", "Weekly digest", "", "<p>How passkeys make sign-in easier: a story.</p>" + a(track, "Open"), "", ""},
		{"crowdfunding", "", "", a(track, "Join our project on Kickstarter"), "", ""},
		{"offer no", "", "", a(track, "Aktiver tilbudet"), "", ""},
		{"short search form", "", "", `<form action="https://a.example/search?src=mail123456789012">Sign in to save <button>Search</button></form>`, "", ""},
		{"verb first", "Welcome", "", "<p>Verify your email and we are done.</p>" + a(track, "Continue"), track, "verify"},
		{"slack invitation", "Mai has invited you to work with them in Slack", "", a("https://join.slack.example/t/acme/invite/abcdefghijk1234567", "Join Now"), "https://join.slack.example/t/acme/invite/abcdefghijk1234567", "invite"},
		{"join by name", "You've been invited to join Acme", "", a(u, "Join Acme"), u, "invite"},
		{"finish creating", "Finish creating your account on Medium", "", a(u, "Create your account"), u, "verify"},
		{"reset clave", "", "", a(u, "Restablecer clave"), u, "reset"},
		{"create account in a newsletter", "Autumn is here", "", story + a(track, "Create your account"), "", ""},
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
