package requests

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// start runs an app and a recorder for it.
func start(t *testing.T, app http.HandlerFunc) *Recorder {
	t.Helper()
	server := httptest.NewServer(app)
	t.Cleanup(server.Close)
	return record(t, server.Listener.Addr().(*net.TCPAddr).Port)
}

func record(t *testing.T, port int) *Recorder {
	t.Helper()
	r, err := Start(port)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	return r
}

var client = &http.Client{
	Transport:     &http.Transport{DisableCompression: true, DisableKeepAlives: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// send makes a request and returns the answer with its body.
func send(t *testing.T, r *Recorder, method, path, body string, header ...string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(method, fmt.Sprintf("http://localhost:%d%s", r.Port, path), strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	got, _ := io.ReadAll(resp.Body)
	return resp, string(got)
}

// wait returns the newest request when it is complete.
func wait(t *testing.T, r *Recorder) Exchange {
	t.Helper()
	for range 500 {
		if list, _ := r.List(); len(list) > 0 && list[0].Done {
			return list[0]
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the request never appeared")
	return Exchange{}
}

func TestRequestAndAnswer(t *testing.T) {
	const password = "my leaked pass"
	r := start(t, func(w http.ResponseWriter, req *http.Request) {
		body, _ := io.ReadAll(req.Body)
		if req.Host != "localhost:"+req.URL.Query().Get("port") || !strings.Contains(string(body), password) || req.Header.Get("Cookie") != "id=leaked-leaked-leaked" || req.URL.RawQuery[:4] != "a;b&" {
			t.Errorf("the app got %s %s %s %v", req.Host, req.URL, body, req.Header)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Set-Cookie", "id=leaked-too; HttpOnly")
		w.WriteHeader(422)
		// FastAPI sends back what is wrong like this.
		fmt.Fprintf(w, `{"detail":[{"loc":["body","password"],"input":%q}]}`, password)
	})
	resp, body := send(t, r, "POST", fmt.Sprintf("/login?a;b&port=%d", r.Port), `{"email":"ali@example.com","password":"`+password+`"}`,
		"Content-Type", "application/json", "Cookie", "id=leaked-leaked-leaked")
	if resp.StatusCode != 422 || !strings.Contains(body, password) || resp.Header.Get("Set-Cookie") != "id=leaked-too; HttpOnly" {
		t.Errorf("the browser must get everything, got %d %s", resp.StatusCode, body)
	}

	e := wait(t, r)
	if e.Method != "POST" || e.Status != 422 || e.Problem != "" || e.Response.Size != int64(len(body)) {
		t.Errorf("got %+v", e)
	}
	if all := fmt.Sprintf("%+v", e); strings.Contains(all, "leaked") {
		t.Errorf("a secret is shown:\n%s", all)
	}
	if !strings.Contains(e.Request.Body, `"email": "ali@example.com"`) || !strings.Contains(e.Response.Body, `"input": "[hidden]"`) {
		t.Errorf("got %s\n%s", e.Request.Body, e.Response.Body)
	}
}

func TestBodies(t *testing.T) {
	zipped := func(text string) string {
		var b bytes.Buffer
		w := gzip.NewWriter(&b)
		io.WriteString(w, text)
		w.Close()
		return b.String()
	}
	for name, tt := range map[string]struct{ kind, encoding, body, want, note string }{
		"gzip":        {"application/json", "gzip", zipped(`{"a":1}`), "{\n  \"a\": 1\n}", ""},
		"huge gzip":   {"text/plain", "gzip", zipped(strings.Repeat("a", 50<<20)), strings.Repeat("a", maxBody), "Only the first 128 KB"},
		"not gzip":    {"text/plain", "gzip", "hello", "", "couldn't be unpacked"},
		"br":          {"text/plain", "br", "hello", "", `packed with "br"`},
		"image":       {"image/png", "", "\x89PNG\r\n\x00\x00", "", "isn't text (image/png)"},
		"old text":    {"text/plain", "", "caf\xe9 is good", "caf\uFFFD is good", ""},
		"large":       {"text/plain", "", strings.Repeat("é", maxBody), "", "Only the first 128 KB"},
		"no content":  {"text/plain", "", "", "", ""},
		"broken type": {"%%", "", "hello", "hello", ""},
	} {
		t.Run(name, func(t *testing.T) {
			r := start(t, func(w http.ResponseWriter, req *http.Request) {
				w.Header().Set("Content-Type", tt.kind)
				if tt.encoding != "" {
					w.Header().Set("Content-Encoding", tt.encoding)
				}
				io.WriteString(w, tt.body)
			})
			if _, got := send(t, r, "GET", "/", "", "Accept-Encoding", "gzip, br"); got != tt.body {
				t.Errorf("the browser got %d bytes, want %d", len(got), len(tt.body))
			}
			m := wait(t, r).Response
			if tt.want != "" && m.Body != tt.want || tt.want == "" && name != "large" && m.Body != "" || !strings.Contains(m.Note, tt.note) || tt.note == "" && m.Note != "" {
				t.Errorf("got %.100q, note %q", m.Body, m.Note)
			}
		})
	}
}

func TestUpload(t *testing.T) {
	r := start(t, func(w http.ResponseWriter, req *http.Request) {
		if _, file, err := req.FormFile("photo"); err != nil || file.Size != 300<<10 {
			t.Errorf("the app got %v %v", file, err)
		}
	})
	var b bytes.Buffer
	form := multipart.NewWriter(&b)
	form.WriteField("city", "Erbil")
	form.WriteField("password", "leaked")
	file, _ := form.CreateFormFile("photo", "me.png")
	file.Write(make([]byte, 300<<10))
	form.Close()
	send(t, r, "POST", "/", b.String(), "Content-Type", form.FormDataContentType())
	if m := wait(t, r).Request; m.Body != "city = Erbil\npassword = [hidden]\nphoto = the file \"me.png\"" {
		t.Errorf("got %q", m.Body)
	}
}

func TestAppIsNotRunning(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	r := record(t, port)
	if resp, body := send(t, r, "GET", "/", ""); resp.StatusCode != 502 || !strings.Contains(body, "Is it running?") {
		t.Errorf("got %d %s", resp.StatusCode, body)
	}
	if e := wait(t, r); e.Status != 0 || !strings.Contains(e.Problem, "Is it running?") {
		t.Errorf("got %+v", e)
	}
}

func TestAppBreaksOff(t *testing.T) {
	r := start(t, func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/half" {
			w.Header().Set("Content-Length", "100")
			io.WriteString(w, "half")
			w.(http.Flusher).Flush()
		}
		panic(http.ErrAbortHandler)
	})
	send(t, r, "GET", "/", "")
	if e := wait(t, r); !strings.Contains(e.Problem, "ended the connection") {
		t.Errorf("got %+v", e)
	}
	send(t, r, "GET", "/half", "")
	if e := wait(t, r); e.Status != 200 || e.Response.Body != "half" || !strings.Contains(e.Problem, "before the answer was complete") {
		t.Errorf("got %+v", e)
	}
}

// Other websites and computers must not get in, and redirects must not lead out.
func TestAddresses(t *testing.T) {
	var r *Recorder
	r = start(t, func(w http.ResponseWriter, req *http.Request) {
		to := req.URL.Query().Get("to")
		w.Header().Set("Location", strings.ReplaceAll(to, "APP", fmt.Sprint(r.AppPort)))
		w.WriteHeader(302)
	})
	if !isLocal(fmt.Sprintf("[::1]:%d", r.Port)) || !isLocal("shop.localhost") {
		t.Error("this computer is locked out")
	}
	for _, host := range []string{"evil.com", "evil.com:18000", "localhost.evil.com", "127.0.0.1.evil.com", "192.168.1.5:80", ""} {
		if isLocal(host) {
			t.Errorf("%q can get in", host)
		}
	}
	req, _ := http.NewRequest("GET", fmt.Sprintf("http://127.0.0.1:%d/", r.Port), nil)
	req.Host = "evil.com"
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if list, _ := r.List(); resp.StatusCode != 403 || len(list) != 0 {
		t.Errorf("got %d, %d requests", resp.StatusCode, len(list))
	}
	here := fmt.Sprintf("http://localhost:%d", r.Port)
	for to, want := range map[string]string{
		"/home":                       "/home",
		"http://localhost:APP/home?a": here + "/home?a",
		"http://127.0.0.1:APP/":       here + "/",
		"https://accounts.google.com": "https://accounts.google.com",
		"http://localhost:1/":         "http://localhost:1/",
	} {
		if resp, _ := send(t, r, "GET", "/?to="+to, ""); resp.Header.Get("Location") != want {
			t.Errorf("%s: got %s, want %s", to, resp.Header.Get("Location"), want)
		}
	}
}

func TestList(t *testing.T) {
	r := start(t, func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/missing.js" {
			w.WriteHeader(404)
		}
	})
	send(t, r, "GET", "/app.js", "", "Sec-Fetch-Dest", "script")
	send(t, r, "GET", "/missing.js", "", "Sec-Fetch-Dest", "script")
	if e := wait(t, r); e.URL != "/missing.js" {
		t.Errorf("got %+v", e)
	}
	for range 500 {
		if _, leftOut := r.List(); leftOut == 1 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	for i := range Keep + 5 {
		send(t, r, "GET", fmt.Sprintf("/%d", i), "")
	}
	list, leftOut := r.List()
	if len(list) != Keep || list[0].URL != fmt.Sprintf("/%d", Keep+4) || list[Keep-1].URL != "/5" || leftOut != 1 {
		t.Errorf("got %d requests, %s to %s, %d left out", len(list), list[0].URL, list[len(list)-1].URL, leftOut)
	}
}

// A stream and a WebSocket must work while they are open.
func TestOpenConnections(t *testing.T) {
	end := make(chan bool)
	r := start(t, func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Upgrade") != "" {
			conn, rw, _ := w.(http.Hijacker).Hijack()
			defer conn.Close()
			io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n")
			line, _ := rw.ReadString('\n')
			io.WriteString(conn, "you said "+line)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, "data: first\n")
		w.(http.Flusher).Flush()
		<-end
	})
	resp, err := client.Get(fmt.Sprintf("http://localhost:%d/stream", r.Port))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if line, _ := bufio.NewReader(resp.Body).ReadString('\n'); line != "data: first\n" {
		t.Errorf("got %q", line)
	}
	if list, _ := r.List(); len(list) != 1 || list[0].Done || list[0].Status != 200 {
		t.Errorf("got %+v", list)
	}
	close(end)
	if e := wait(t, r); e.Response.Body != "data: first\n" {
		t.Errorf("got %+v", e)
	}

	conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", r.Port))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	fmt.Fprintf(conn, "GET /ws HTTP/1.1\r\nHost: localhost\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n")
	answer := bufio.NewReader(conn)
	for line := "."; line != "\r\n"; { // the headers
		if line, err = answer.ReadString('\n'); err != nil {
			t.Fatal(err)
		}
	}
	io.WriteString(conn, "hello\n")
	if all, _ := io.ReadAll(answer); string(all) != "you said hello\n" {
		t.Errorf("got %q", all)
	}
	conn.Close()
	if e := wait(t, r); e.Status != 101 {
		t.Errorf("got %+v", e)
	}
}

func TestPort(t *testing.T) {
	first := record(t, 17613)
	if first.Port != 27613 {
		t.Errorf("got port %d", first.Port) // only if something else uses it
	}
	if second := record(t, 17613); second.Port == first.Port || second.Port == 0 {
		t.Errorf("got port %d", second.Port)
	}
}
