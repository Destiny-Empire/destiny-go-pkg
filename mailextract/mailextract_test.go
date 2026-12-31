package mailextract

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func load(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

func TestCodeGolden(t *testing.T) {
	var cases []struct{ Subject, Body, Plain, Six, Best string }
	load(t, "otp.json", &cases)
	if len(cases) < 10 {
		t.Fatalf("only %d cases", len(cases))
	}
	for _, c := range cases {
		plain := Text(c.Body)
		if plain != c.Plain {
			t.Errorf("Text(%q) = %q, want %q", c.Body, plain, c.Plain)
		}
		if got := Code(0, c.Subject, plain); got != c.Best {
			t.Errorf("Code(0, %q, %q) = %q, want %q", c.Subject, plain, got, c.Best)
		}
		if got := Code(6, c.Subject, plain); got != c.Six {
			t.Errorf("Code(6, %q, %q) = %q, want %q", c.Subject, plain, got, c.Six)
		}
	}
}

func TestLinkGolden(t *testing.T) {
	var cases []struct{ Name, Subject, HTML, Text, URL, Kind, Label string }
	load(t, "magic-link.json", &cases)
	if len(cases) < 15 {
		t.Fatalf("only %d cases", len(cases))
	}
	for _, c := range cases {
		var got Link
		if l := Detect(c.Subject, c.Text, c.HTML).Link; l != nil {
			got = *l
		}
		if got.URL != c.URL || got.Kind != c.Kind || got.Label != c.Label {
			t.Errorf("%s: got %+v, want %q %q %q", c.Name, got, c.URL, c.Kind, c.Label)
		}
	}
}

func TestDetectLink(t *testing.T) {
	const u = "https://a.example/x?t=1"
	cases := []struct{ name, text, html, url, kind string }{
		{"NBSP inside a login phrase", "To sign\u00a0in open " + u, "", u, "login"},
		{"NBSP inside opt out", "opt\u00a0out here, or log in: " + u, "", "", ""},
		{"nbsp entity in label", "", `<a href="` + u + `">Sign&nbsp;in</a>`, u, "login"},
		{"entity-encoded Vietnamese label", "", `<a href="` + u + `">&#272;&#259;ng nh&#7853;p</a>`, u, "login"},
		{"legacy entity name in query is not decoded", "", `<a href="https://a.example/x?a=1&copy=2&amp;reg=3">Sign in</a>`, "https://a.example/x?a=1&copy=2&reg=3", "login"},
		{"other quote inside href", "", `<a href="https://a.example/x?n=O'Neil">Sign in</a>`, "https://a.example/x?n=O'Neil", "login"},
		{"gt inside an earlier attribute", "", `<a title="a > b" href="` + u + `">Sign in</a>`, u, "login"},
		{"data-href is not href", "", `<a data-href="https://bad.example/" href="` + u + `">Sign in</a>`, u, "login"},
		{"entity-encoded javascript scheme", "", `<a href="&#106;avascript:alert(1)">Sign in</a>`, "", ""},
		{"URL in angle brackets", "Sign in <" + u + ">", "", u, "login"},
		{"URL only visible in html", "", "<p>Sign in: " + u + "</p>", u, "login"},
		{"label decides the kind over the url", "", `<a href="https://a.example/login/v?t=1">Verify your email</a>`, "https://a.example/login/v?t=1", "verify"},
		{"help link", "", `<a href="` + u + `">Login help</a>`, "", ""},
		{"stray percent sign", "", `<a href="https://a.example/x?p=100%&t=1">Sign in</a>`, "https://a.example/x?p=100%&t=1", "login"},
		{"no host", "", `<a href="https:///x">Sign in</a>`, "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var url, kind string
			if l := Detect("", c.text, c.html).Link; l != nil {
				url, kind = l.URL, l.Kind
			}
			if url != c.url || kind != c.kind {
				t.Fatalf("got %q %q, want %q %q", url, kind, c.url, c.kind)
			}
		})
	}
}

func TestDetectCode(t *testing.T) {
	cases := []struct{ name, subject, text, html, want string }{
		{"text first", "", "code 111222", "<p>code 333444</p>", "111222"},
		{"text is only a stub", "", "View the HTML version", "<p>Your code: 333444</p>", "333444"},
		{"entity-encoded Vietnamese", "", "", "<p>M&atilde; c&#7911;a b&#7841;n: 739214</p>", "739214"},
		{"numeric entity is not a code", "", "", "<p>Your code&#8203;</p>", ""},
		{"css, comments, attributes and head", "", "", `<head><title>code 888888</title></head><style>.code{color:#123456}</style><!-- code > 999999 --><td width="600000">code</td><p>Code: <b>739214</b></p>`, "739214"},
		{"subject only", "Your code: 1234", "", "", "1234"},
		{"grouped digits split by nbsp", "", "", "<p>verification code 482&nbsp;913</p>", "482913"},
		{"nothing", "Hi", "Total 250000", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Detect(c.subject, c.text, c.html).Code; got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestCodeLength(t *testing.T) {
	if got := FindCode(4, "", "code 482913 or pin 7731", ""); got != "7731" {
		t.Errorf("got %q", got)
	}
	if got := Code(3, "code 123"); got != "" {
		t.Errorf("unsupported length: got %q", got)
	}
}

func TestLinksRanked(t *testing.T) {
	links := Links(`<a href="https://a.example/login">Home</a><a href="https://a.example/b">Verify email</a><a href="https://a.example/c">Sign in</a>`, "")
	if len(links) != 3 || links[0].Kind != "verify" || links[1].Kind != "login" || !links[1].Strong || links[2].Strong {
		t.Fatalf("got %+v", links)
	}
}

// Mail bodies are attacker controlled: hostile input must stay cheap.
func TestHostileInputIsBounded(t *testing.T) {
	for name, s := range map[string]string{
		"digits":  strings.Repeat("1234 ", 1<<20),
		"grouped": strings.Repeat("12 34 5a ", 1<<19),
		"anchors": strings.Repeat(`<a href="https://a.example/">x</a>`, 1<<17),
		"open":    strings.Repeat(`<a href="`, 1<<19),
		"urls":    strings.Repeat("https://a.example/ ", 1<<18),
		"invalid": strings.Repeat("\xff\xc3", 1<<21),
	} {
		start := time.Now()
		Detect(s, s, s)
		if d := time.Since(start); d > 5*time.Second {
			t.Errorf("%s took %v", name, d)
		}
	}
}

func TestDetectedJSON(t *testing.T) {
	b, _ := json.Marshal(Detect("", "", `<a href="https://a.example/x">Sign in</a>`))
	if want := `{"code":"","link":{"url":"https://a.example/x","kind":"login","label":"Sign in"}}`; string(b) != want {
		t.Errorf("got %s", b)
	}
	if b, _ = json.Marshal(Detect("Hi", "", "")); string(b) != `{"code":""}` {
		t.Errorf("got %s", b)
	}
}
