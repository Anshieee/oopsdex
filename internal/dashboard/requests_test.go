package dashboard

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/requests"
)

var login = requests.Exchange{
	ID: 7, Start: time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC), Method: "POST", URL: "/login?from=/a/very/long/path/that/does/not/fit",
	Status: 422, Duration: 34 * time.Millisecond, Done: true,
	Request:  requests.Message{Headers: []string{"Accept: */*"}, Body: "email = ali@example.com\npassword = [hidden]", Size: 40},
	Response: requests.Message{Headers: []string{"Content-Type: application/json"}, Body: "{\n  \"message\": \"" + strings.Repeat("word ", 40) + "\"\n}", Note: "Only the first 128 KB are shown.", Size: 2048},
}

func TestRequestItem(t *testing.T) {
	s := NewScreen(100, 44, true)
	press(s, KeyThirdTab)
	waiting, failed := login, login
	waiting.ID, waiting.Status, waiting.Done = 8, 0, false
	failed.ID, failed.Status, failed.Problem = 9, 0, "Is it running?"
	s.ShowRequests(Tab{items: []item{requestItem(failed), requestItem(waiting), requestItem(login)}})
	wantText(t, s, "3 Requests (3)", "● POST /login?from", "422 Unprocessable Entity · 15:04:05 · 34 ms · 2.0 KB", "waiting for the answer", "no answer · ")
	if strings.Contains(text(t, s), "read again") {
		t.Error("requests can't be read again")
	}
	press(s, KeyEnter)
	wantText(t, s, "Is it running?")
	press(s, KeyBack, KeyEnd, KeyEnter)
	wantText(t, s, "Request\n    email = ali@example.com\n    password = [hidden]\n", "Answer\n    {\n      \"message\": \"word", "\n      word",
		"Only the first", "Request headers\n    Accept: */*", "It can't know every secret")

	// An open request stays open when others arrive, until it is gone.
	newer := login
	newer.ID, newer.URL = 10, "/newer"
	s.ShowRequests(Tab{items: []item{requestItem(newer), requestItem(login)}})
	wantText(t, s, "POST /login")
	s.ShowRequests(Tab{items: []item{requestItem(newer)}})
	wantText(t, s, "▌● POST /newer")
	newest := login
	newest.ID, newest.URL = 11, "/newest"
	s.ShowRequests(Tab{items: []item{requestItem(newest), requestItem(newer)}})
	wantText(t, s, "▌● POST /newest")
}

func TestSizes(t *testing.T) {
	if got := strings.Join([]string{size(1), size(999), size(1536), size(5 << 20), duration(0), duration(1500 * time.Millisecond)}, " "); got != "1 byte 999 bytes 1.5 KB 5.0 MB 1 ms 1.5 s" {
		t.Errorf("got %s", got)
	}
}

func TestRunWithApp(t *testing.T) {
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, `{"ok":true}`) }))
	defer app.Close()
	recorder, err := requests.Start(app.Listener.Addr().(*net.TCPAddr).Port)
	if err != nil {
		t.Fatal(err)
	}
	defer recorder.Close()
	m := newMemory()
	done := make(chan error)
	go func() { done <- m.run(empty, recorder, nil, true) }()
	address := fmt.Sprintf("http://localhost:%d", recorder.Port)
	m.waitFor(t, address)
	response, err := http.Get(address + "/hello")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	m.waitFor(t, "GET /hello")
	m.waitFor(t, "11 bytes")
	io.WriteString(m.keys, "\r")
	m.waitFor(t, `"ok": true`)
	io.WriteString(m.keys, "q")
	if err := <-done; err != nil {
		t.Error(err)
	}
	m.checkRestored(t)
}
