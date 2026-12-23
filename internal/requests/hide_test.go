package requests

import (
	"net/http"
	"strings"
	"testing"
)

func TestIsSecret(t *testing.T) {
	for _, name := range []string{"password", "user[password]", "newPassword_confirmation", "X-Api-Key", "api_key", "_token",
		"access_token", "XSRF-TOKEN", "client_secret", "PHPSESSID", "laravel_session", "card_number", "cvc", "Passwort"} {
		if !isSecret(name) {
			t.Errorf("%s isn't seen as a secret", name)
		}
	}
	for _, name := range []string{"name", "email", "author", "keyboard", "compass", "code", "shipping", "passenger", "keys", ""} {
		if isSecret(name) {
			t.Errorf("%s is seen as a secret", name)
		}
	}
}

// The word "leak" is in every secret, and must never be shown.
func TestBody(t *testing.T) {
	const jwt = "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJsZWFrIn0.leakleakleak"
	for name, tt := range map[string]struct{ kind, body, want string }{
		"json": {"application/json", `{"user":{"name":"Ali","password":"leak"},"ids":[1,2],"empty":{},"none":[]}`, `{
  "user": {
    "name": "Ali",
    "password": "[hidden]"
  },
  "ids": [
    1,
    2
  ],
  "empty": {},
  "none": []
}`},
		"what isn't secret stays": {"application/json", `{"password":null,"token":"","has_password":true,"max_tokens":200,"price":1.50,"text":"a\/b \u0633"}`, `{
  "password": null,
  "token": "",
  "has_password": true,
  "max_tokens": 200,
  "price": 1.50,
  "text": "a/b س"
}`},
		"numbers and lists":   {"application/json", `{"pin":987654,"tokens":["leak1",{"a":"leak2 }"}],"x":1}`, "{\n  \"pin\": \"[hidden]\",\n  \"tokens\": \"[hidden]\",\n  \"x\": 1\n}"},
		"a name in disguise":  {"application/json", `{"pass\u0077ord":"leak"}`, "{\n  \"password\": \"[hidden]\"\n}"},
		"messages of a form":  {"application/problem+json", `{"errors":{"password":["Too short."]}}`, "{\n  \"errors\": {\n    \"password\": [\n      \"Too short.\"\n    ]\n  }\n}"},
		"json in json":        {"application/json", `{"payload":"{\"password\":\"leak\",\"a\":1}"}`, "{\n  \"payload\": \"{\\\"password\\\": \\\"[hidden]\\\",\\\"a\\\": 1}\"\n}"},
		"cut in a secret":     {"application/json", `{"a":1,"password":"lea`, "{\n  \"a\": 1,\n  \"password\": \"[hidden]\""},
		"cut after a name":    {"application/json", `{"a":[1,{"b":`, "{\n  \"a\": [\n    1,\n    {\n      \"b\": "},
		"many values":         {"application/x-ndjson", "{\"a\":1}\n{\"a\":2}\n", "{\n  \"a\": 1\n}\n{\n  \"a\": 2\n}"},
		"a token in a text":   {"application/json", `["use ` + jwt + ` now"]`, "[\n  \"use [hidden] now\"\n]"},
		"broken json":         {"application/json", `{"a": 'x', "password": "leak"}`, `{"a": 'x', "password": [hidden]}`},
		"json without a type": {"", `{"a":1}`, "{\n  \"a\": 1\n}"},
		"form":                {"application/x-www-form-urlencoded", "name=Ali+B&user%5Bpassword%5D=leak%21&note=&_token=leak", "name = Ali B\nuser[password] = [hidden]\nnote = \n_token = [hidden]"},
		"form fields in html": {"text/html", `<meta name="csrf-token" content="leakleak"><input value='leak' type=password><input name="_token" data-x="a>b" value="leakleak"><input name="city" value="Erbil">`,
			`<meta name="csrf-token" content="[hidden]"><input value="[hidden]" type=password><input name="_token" data-x="a>b" value="[hidden]"><input name="city" value="Erbil">`},
		"json in html":  {"text/html", `<div data-page="{&quot;csrf_token&quot;:&quot;leak&quot;,&quot;a&quot;:1}"><script>let apiKey = 'leak'; x = {token: "leak"}</script>`, `<div data-page="{&quot;csrf_token&quot;:[hidden],&quot;a&quot;:1}"><script>let apiKey = [hidden]; x = {token: [hidden]}</script>`},
		"xml":           {"application/xml", "<user><password>leak &amp; more</password><city>Erbil</city></user>", "<user><password>[hidden]</password><city>Erbil</city></user>"},
		"settings":      {"text/plain", "DB_PASSWORD=leak\nAPP_NAME=Shop\nURL=mysql://root:leak@localhost/db", "DB_PASSWORD=[hidden]\nAPP_NAME=Shop\nURL=mysql://root:[hidden]@localhost/db"},
		"known secrets": {"text/plain", "ghp_leakleakleakleakleak1 AKIALEAKLEAKLEAKLEAK Bearer leakleakleakleak", "[hidden] [hidden] Bearer [hidden]"},
		"a private key": {"text/plain", "a -----BEGIN RSA PRIVATE KEY-----\nleak\n", "a [hidden]"},
	} {
		t.Run(name, func(t *testing.T) {
			got := (&hider{}).body(tt.kind, tt.body)
			if got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestURL(t *testing.T) {
	for in, want := range map[string]string{
		"/users/12?page=2&sort=name":  "/users/12?page=2&sort=name",
		"/?api_key=leak&a=1":          "/?api_key=[hidden]&a=1",
		"/?user%5Bpassword%5D=leak":   "/?user%5Bpassword%5D=[hidden]",
		"/login?code=4/0leakleakleak": "/login?code=[hidden]",
		"/?code=IQ":                   "/?code=IQ",
		"/reset-password/leak5f0c1b2d3e4f5a6b7c8d9e0f1a2b3c4d5e6f?email=a": "/reset-password/[hidden]?email=a",
		"/orders/0b7e9f0e-6f1c-4d0c-9d7a-2f9f1c0a7b11":                     "/orders/0b7e9f0e-6f1c-4d0c-9d7a-2f9f1c0a7b11",
		"http://a.com/#access_token=x":                                     "http://a.com/#access_token=[hidden]",
		"http://a.com/?x=1#access_token=leak&y=2":                          "http://a.com/?x=1#access_token=[hidden]&y=2",
		"/%zz?a=%zz": "/%zz?a=%zz",
	} {
		if got := (&hider{}).url(in); got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
}

func TestHeaders(t *testing.T) {
	h := &hider{}
	got := strings.Join(h.headers(http.Header{
		"Cookie":        {"theme=leak; laravel_session=leakleakleakleak%3D"},
		"Set-Cookie":    {"id=leak; Path=/; HttpOnly", "gone=; Max-Age=0"},
		"Authorization": {"Basic YWxpOmxlYWs="}, // ali:leak
		"X-Api-Key":     {"leak"},
		"Referer":       {"http://localhost/?token=leak"},
		"Accept":        {"text/html"},
	}), "\n")
	want := `Accept: text/html
Authorization: Basic [hidden]
Cookie: theme=[hidden]; laravel_session=[hidden]
Referer: http://localhost/?token=[hidden]
Set-Cookie: gone=; Max-Age=0
Set-Cookie: id=[hidden]; Path=/; HttpOnly
X-Api-Key: [hidden]`
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	// Found in one place, hidden everywhere: also in the form of a link or a web page.
	h.remember(`a&"b c`)
	if got := h.known(`leak leakleakleakleak= a%26%22b+c a&amp;&#34;b c a&\"b c`); got != "[hidden] [hidden] [hidden] [hidden] [hidden]" {
		t.Errorf("got %s", got)
	}
}

// Whatever a request contains, Oopsdex must neither crash nor hang.
func FuzzBody(f *testing.F) {
	f.Add("application/json", `{"a":[1,"\u12",{"password":{"x":"}`)
	f.Add("text/html", `<input value="<meta name=token`)
	f.Add("", `[[[[{{{"`)
	f.Fuzz(func(t *testing.T, kind, body string) {
		h := &hider{}
		h.known(h.body(kind, body))
		h.url(body)
		h.header("Cookie", body)
	})
}
