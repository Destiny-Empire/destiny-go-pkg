package mailextract

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Mails modelled on what services send; each one was once answered wrongly.
func TestRealisticCodes(t *testing.T) {
	for _, c := range []struct{ body, want string }{
		{"Quý khách đang chuyển tiền 500000 VND tới tài khoản ****1234. Mã OTP của quý khách là 829104", "829104"},
		{"Ma OTP cho giao dich so tien 250000 VND la 829104", "829104"},
		{"Ngày 28/12/2026, bạn đã yêu cầu đăng nhập. Mã xác nhận của bạn là 4829", "4829"},
		{"Requested on December 28, 2026 from Hanoi. Your sign-in code is 4829", "4829"},
		{"Dec 28, 2026 - Your login code: 48291034", "48291034"},
		{"Hotline 19001234. Mã đăng nhập của bạn là 4829", "4829"},
		{"Order 739214 is out for delivery. Share PIN 4829 with the driver", "4829"},
		{"Ticket 100234. Your verification code is 829104", "829104"},
		{"Account 100234 requested a code. Your code: 829104", "829104"},
		{"Mã OTP của bạn là 7731. Không chia sẻ. Mã yêu cầu: 204518", "7731"},
		{"Your code is 4821. Do not share. Acme Pvt Ltd, Bengaluru 560103", "4821"},
		{"Your security code is 83920174. Ref code 940251", "83920174"},
		{"Your code for your Acme account is 829104", "829104"},
		{"Your verification code for account 100234 is 829104", "829104"},
		{"OTP to confirm your order is 829104", "829104"},
		{"G-482913 is your Google verification code", "482913"},
		{"829104 là mã xác minh Facebook của bạn", "829104"},
		{"Dùng 829104 để xác minh tài khoản", "829104"},
		{"Enter this code to sign in. It expires in 10 minutes. 829104", "829104"},
		{"Ma xac nhan cua ban la 829104", "829104"},
		{"Ma kich hoat tai khoan cua ban la 829104", "829104"},
		{"Your verification code 4 8 2 9 1 3 expires soon", "482913"},
		{"Your code: <482913>", "482913"},
		{"if a < b your code is 482913 and c > d", "482913"},
		{"if x <y your code is 482913", "482913"},
		{"Your code is 2026", "2026"},
		{"Your code is 482 913", "482913"},
		{"Your code is below to verify your account. 829104", "829104"},
		{"Enter this code to verify your account 829104", "829104"},
		{"Here is your code. Use it to verify your account: 829104", "829104"},
		{"Never share your code. Acme will never call you about your account. 829104", "829104"},
		{"Nhập mã này để xác minh tài khoản 829104", "829104"},
		{"Use the code below. It is 829104", "829104"},
		{"Enter this code to sign in. 829104 If you did not request it, ignore this mail", "829104"},
		{"The code we sent to your phone ending 4821 is 829104", "829104"},
		{"Ma\u0303 xa\u0301c nha\u0323\u0302n cu\u0309a ba\u0323n la\u0300 829104", "829104"}, // decomposed
		{"Your code: 1234 or 482913", "482913"},

		{"Mật khẩu của bạn đã được thay đổi vào ngày 28/12/2026. © 2026 Google LLC", ""},
		{"Mật khẩu đã thay đổi. Liên hệ hotline 19006035", ""},
		{"Mã đơn hàng: 48291034", ""},
		{"Your verification code was sent by SMS. Acme, 1600 Amphitheatre Parkway, Mountain View, CA 94043", ""},
		{"Your verification code was sent by SMS. 1600 Amphitheatre Parkway, Mountain View", ""},
		{"We sent a code to the number ending 4821. Enter it to sign in.", ""},
		{"A sign-in code was requested for card ending 4821", ""},
		{"Mã OTP đã gửi tới số điện thoại đuôi 4821", ""},
		{"Zip code 94043 1234", ""},
		{"Mã đơn hàng của bạn là 48291034", ""},
		{"Mã vận đơn 829104 đang được giao", ""},
		{"Your booking code is 829104", ""},
		{"Hóa đơn số 00012345, mã số thuế 0101234", ""},
		{"Giao dịch 500000 VND thành công. Không cung cấp mã OTP cho bất kỳ ai", ""},
		{"Use code NEWYEAR for 20% off. © 2026 Acme", ""},
		{"Đăng nhập mới vào tài khoản lúc 10:30 năm 2026", ""},
		{"Your order 12345678 shipped. We sent a code to your phone", ""},
		{"Enter the code for order 739214", ""},
	} {
		if got := Detect("", c.body, "").Code; got != c.want {
			t.Errorf("%q: got %q, want %q", c.body, got, c.want)
		}
	}
}

func TestRealisticLinks(t *testing.T) {
	a := func(url, label string) string { return `<a href="` + url + `">` + label + `</a> ` }
	const track = "https://u1.ct.sendgrid.net/ls/click?upn=u001.AbCdEfGhIjKlMnOpQrStUvWx"
	for _, c := range []struct{ name, subject, text, html, url, kind string }{
		{"nav login before verify button", "Xác minh email", "", a("https://acme.vn/login", "Đăng nhập") + a(track, "Xác minh email"), track, "verify"},
		{"tracked nav login before verify button", "Welcome", "", a(track+"1", "Sign in") + a(track, "Verify email"), track, "verify"},
		{"tracked nav login before reset button", "Reset your password", "", a(track+"1", "Sign in") + a(track, "Reset password"), track, "reset"},
		{"plain login page is not a sign-in link", "News", "", a("https://acme.vn/login?utm_source=mail", "Log in"), "", ""},
		{"home page", "Verify", "Acme (https://acme.com) Please verify your email: " + track, "", track, "verify"},
		{"change password", "Reset", "", a("https://fb.example/recover/cancel/?n=1", "let us know") + a("https://fb.example/recover/code/?n=482913", "Change Password"), "https://fb.example/recover/code/?n=482913", "reset"},
		{"designing", "News", "", a("https://a.example/p/1", "Designing with AI") + a("https://a.example/b/1", "Read more from our blog in Vietnamese"), "", ""},
		{"deactivate", "Account", "", a("https://a.example/x?t=1", "Deactivate account"), "", ""},
		{"not you", "New login", "", a("https://a.example/x?t=1", "Didn't sign in? Lock account"), "", ""},
		{"order", "Order", "", a("https://a.example/order-confirmation/1", "View your order") + a("https://a.example/x", "Xác nhận đơn hàng") + a("https://a.example/confirm-received/1", "Đã nhận được hàng"), "", ""},
		{"settings page", "New sign-in", "If you did not sign in, visit https://github.example/settings/security", "", "", ""},
		{"unsubscribe line below", "", "Verify your email: https://a.example/m?t=1\n\nUnsubscribe: https://a.example/u", "", "https://a.example/m?t=1", "verify"},
		{"forgot password line below", "", "Sign in: https://a.example/m?t=1\nForgot your password? Reset it in settings.", "", "https://a.example/m?t=1", "login"},
		{"link before the words", "", "https://a.example/m?t=1 is your sign-in link", "", "https://a.example/m?t=1", "login"},
		{"support in the name", "", "", a("https://a.example/m?t=1", "Sign in to Zendesk Support"), "https://a.example/m?t=1", "login"},
		{"accept terms", "", "", a("https://a.example/m?t=1", "Accept terms and verify email"), "https://a.example/m?t=1", "verify"},
		{"camel case path", "", "", a("https://a.example/confirmEmail?t=1", "Continue"), "https://a.example/confirmEmail?t=1", "verify"},
		{"author page", "", "", a("https://a.example/author/1", "Continue"), "", ""},
		{"quote inside unquoted value", "", "", `<a href="https://a.example/m?t=1" data-x=it's>Verify email</a>`, "https://a.example/m?t=1", "verify"},
		{"stray quote", "", "", `<a title="5" screen" href="https://a.example/m?t=1">Verify email</a>`, "https://a.example/m?t=1", "verify"},
		{"unclosed anchor", "", "", `<a href="https://a.example/m?t=1">Verify email`, "https://a.example/m?t=1", "verify"},
		{"visible URL with break hints", "Sign in", "", `<p>Sign in with this link:</p><a href="https://a.example/magic?token=abcdefghijklmnopqrstuvwxyz">https://a.example/magic?token=abcdefgh<wbr>ijklmnopqrstuvwxyz</a>`, "https://a.example/magic?token=abcdefghijklmnopqrstuvwxyz", "login"},
		{"visible URL cut short", "Sign in", "", `<p>Sign in with this link:</p><a href="https://a.example/magic?token=abcdefghijklmnopqrstuvwxyz">https://a.example/magic?token=abcd <b>efgh</b></a>`, "https://a.example/magic?token=abcdefghijklmnopqrstuvwxyz", "login"},
		{"help page", "", "", a("https://a.example/help/2sv", "Learn more about two-step verification"), "", ""},
		{"blog of auth0", "", "", a("https://auth0.com/blog/post-1", "Read article") + a("https://auth0.com/p/1", "Pricing"), "", ""},
		{"blog post", "", "", a("https://a.example/blog/reset-your-sleep", "Read article"), "", ""},
		{"click here", "", "", "<p>To verify your email " + a(track, "click here") + "</p>", track, "verify"},
		{"click here for something else", "", "", "<p>Thanks for confirming your email. For our offers " + a(track, "click here") + "</p>", "", ""},
		{"click here if it was not you", "", "", "<p>If you didn't sign in, " + a(track, "click here") + "</p>", "", ""},
		{"unescaped ampersands", "", "", `<p>Sign in: https://a.example/magic?a=1&copy=2&reg=3&token=abc</p>`, "https://a.example/magic?a=1&copy=2&reg=3&token=abc", "login"},
		{"escaped plain text", "", "Sign in: https://a.example/magic?token=abc&amp;x=1", "", "https://a.example/magic?token=abc&x=1", "login"},
		{"inside a comment", "", "", `<!-- ` + a("https://a.example/m?t=1", "Sign in") + `-->`, "", ""},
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

func TestBrokenMarkup(t *testing.T) {
	for name, h := range map[string]string{
		"comment opened inside style": "<style><!-- .a{} </style><p>Your code: 482913</p><!-- end -->",
		"head never closed":           "<html><head><title>x</title><body><p>Your code: 482913</p><blockquote><head></head></blockquote>",
		"image over 1 MB":             `<img src="data:image/png;base64,` + strings.Repeat("A", 1<<21) + `"><p>Your code: 482913</p>`,
		"gt inside attribute":         `<td title="code > 999999">x</td><p>Your code: 482913</p>`,
		"upper case":                  "<STYLE>code 999999</STYLE><P>Your code: 482913</P>",
	} {
		if got := Detect("", "", h).Code; got != "482913" {
			t.Errorf("%s: got %q", name, got)
		}
	}
}

// A preview is cut at a fixed length: whatever touches the cut is not trustworthy.
func TestDetectPreview(t *testing.T) {
	long := strings.Repeat("x", 170) + " Your code is "
	for _, c := range []struct{ subject, preview, want string }{
		{"Acme", "Your code is 482913", "482913"},
		{"Acme", long + "482913. Bye", "482913"},
		{"Acme", long + "482913", ""},
		{"Your code: 7731", long + "4829", "7731"},
	} {
		if d := DetectPreview(c.subject, c.preview); d.Code != c.want || d.Link != nil {
			t.Errorf("%q: got %+v, want %q", c.preview, d, c.want)
		}
	}
	if d := DetectPreview("Sign in", "Sign in: https://a.example/magic?token=eyJhbG"); d.Link != nil {
		t.Errorf("a preview must not yield a link: %+v", d.Link)
	}
}

func TestCostIsLinear(t *testing.T) {
	for _, unit := range []string{
		"<head><body>", "<head></p><body>", "<head></head>", "To verify click <a href='https://a.example/x?t=1'>here</a>", "<head><style></style>", "<script><style></style>", `<a '<a ></a>' "`, `<a x="`, "<a href='", "<head>", "<!--", "<style>", "<a ", "<",
		"code 1234 ", "otp 12-34 ", "verify https://a.example/x?t=1 ", `<a href="https://a.example/x?t=1">sign in</a>`, "&amp;", "sign in ", "4 8 2 9 1 3 x ", "code 12 34 5a ", "https://a.example/ ", "\xff\xc3",
		"code K7PX92 ", "K7PX92 code: ", "Your code:\nABCDEF\n", "ABCDEF\n", "Your code is ABCD-1234 for x ", "K7PX92\n", "A B C D ", "1|", "验证码", "验证码 A1B2 ", "a-", "Verify\n1234\n",
		`<form action="https://a.example/x?t=1">`, `<area href="https://a.example/x?t=1">`, "<https://", "<https://a.example/\n", "٤", "<p>4</p>",
	} {
		s := strings.Repeat(unit, (4<<20)/len(unit))
		start := time.Now()
		Detect(s, s, s)
		d := time.Since(start)
		if t.Logf("%-50q %v", unit, d); d > 2*time.Second {
			t.Errorf("%q: %v for 4 MB", unit, d)
		}
	}
}

func BenchmarkNewsletter(b *testing.B) {
	var h strings.Builder
	for i := 0; h.Len() < 100<<10; i++ {
		fmt.Fprintf(&h, `<tr><td style="padding:0 12px;color:#334455" width="600"><a href="https://t.example/c?u=%d">Read story %d</a> Lorem ipsum dolor sit amet 2026</td></tr>`, i, 1000+i)
	}
	for range b.N {
		Detect("Weekly news", "", h.String())
	}
}
