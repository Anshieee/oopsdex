package watch

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestMain lets this test program also play the app that is watched.
func TestMain(m *testing.M) {
	if os.Getenv("OOPSDEX_TEST_APP") != "" {
		client := &http.Client{Transport: &http.Transport{
			Proxy:           http.ProxyFromEnvironment,
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // oopsdex:ignore the server of the test
		}}
		for _, address := range os.Args[1:] {
			response, err := client.Get(address)
			if err != nil {
				fmt.Println("failed")
				continue
			}
			body, _ := io.ReadAll(response.Body)
			fmt.Println(response.StatusCode, string(body))
		}
		os.Exit(3)
	}
	os.Exit(m.Run())
}

// internet answers for every address. "down.shop.com" can't be reached.
func internet(t *testing.T) func(context.Context, string, string) (net.Conn, error) {
	answer := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s %s via=%q", r.Host, r.URL.Path, r.Header.Get("X-Forwarded-For")+r.Header.Get("Via"))
	})
	plain, encrypted := httptest.NewServer(answer), httptest.NewTLSServer(answer)
	t.Cleanup(plain.Close)
	t.Cleanup(encrypted.Close)
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, _ := net.SplitHostPort(address)
		if host == "down.shop.com" {
			return nil, fmt.Errorf("no such host")
		}
		to := plain
		if port == "443" {
			to = encrypted
		}
		return (&net.Dialer{}).DialContext(ctx, network, to.Listener.Addr().String())
	}
}

func direct(*http.Request) (*url.URL, error) { return nil, nil }

func TestRun(t *testing.T) {
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "a.js"), []byte("\nfetch('https://api.shop.com')\nfetch(`https://${x}.cdn.com`)"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "https://api.shop.com/a", "https://api.shop.com/b", "http://api.shop.com/c",
		"https://api.stripe.com", "https://eu.cdn.com", "https://down.shop.com", "http://example.com")
	cmd.Env = append(os.Environ(), "OOPSDEX_TEST_APP=1", "HTTPS_PROXY=http://old.proxy", "https_proxy=http://old.proxy", "NO_PROXY=*")
	var out strings.Builder
	cmd.Stdout = &out

	var first []string
	seen := &recorder{services: loadServices(t), index: map[string]int{}, onNew: func(a Address) { first = append(first, a.Name) }}
	p := newProxy(seen.saw)
	p.dial, p.upstream = internet(t), direct
	live, err := run(cmd, folder, seen, p)
	if err != nil {
		t.Fatal(err)
	}

	wantOut := `200 api.shop.com /a via=""
200 api.shop.com /b via=""
200 api.shop.com /c via=""
200 api.stripe.com / via=""
200 eu.cdn.com / via=""
failed
200 example.com / via=""
`
	if out.String() != wantOut {
		t.Errorf("the app got:\n%s\nwant:\n%s", out.String(), wantOut)
	}
	if live.ExitCode != 3 || live.Stopped || !live.CodeRead {
		t.Errorf("got %+v", live)
	}
	var got []string
	for _, a := range live.Addresses {
		got = append(got, fmt.Sprintf("%s %s %d %v %v", a.Group, a.Name, a.Connections, a.Reached, a.Places))
	}
	want := []string{
		"look http://api.shop.com 1 true [{a.js 2}]",
		"look http://example.com 1 true []", // only an example in code, but here it is real
		"unknown api.shop.com 1 true [{a.js 2}]",
		"unknown down.shop.com 1 false []",
		"unknown eu.cdn.com 1 true [{a.js 3}]",
		"known api.stripe.com 1 true []",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if len(first) != len(want) || first[0] != "api.shop.com" {
		t.Errorf("told about %v", first)
	}
}

func TestRunMissingProgram(t *testing.T) {
	if _, err := Command(exec.Command("oopsdex-no-such-program"), t.TempDir(), nil, nil); err == nil {
		t.Error("no error")
	}
}

// send gives one request to a proxy and returns the first line of the answer.
func send(t *testing.T, address, request string) string {
	t.Helper()
	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	io.WriteString(conn, request)
	answer := make([]byte, 12)
	io.ReadFull(conn, answer)
	return string(answer)
}

func TestProxyRefusesOthers(t *testing.T) {
	p := newProxy(func(host string, plain, reached bool) { t.Errorf("saw %s", host) })
	p.upstream = direct
	p.dial = func(context.Context, string, string) (net.Conn, error) { return nil, fmt.Errorf("opened a connection") }
	server := httptest.NewServer(p)
	defer server.Close()
	address := server.Listener.Addr().String()
	// What a website in the browser can send to it.
	if got := send(t, address, "GET / HTTP/1.1\r\nHost: "+address+"\r\n\r\n"); got != "HTTP/1.1 400" {
		t.Errorf("a normal request: %s", got)
	}
	if got := send(t, address, "CONNECT shop.com HTTP/1.1\r\nHost: shop.com\r\n\r\n"); got != "HTTP/1.1 400" {
		t.Errorf("no port: %s", got)
	}
}

// A computer in a company often needs a proxy itself. Ours must use that one.
func TestProxyBehindProxy(t *testing.T) {
	var mu sync.Mutex
	var asked []string
	company := newProxy(func(string, bool, bool) {})
	company.dial, company.upstream = internet(t), direct
	outer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked = append(asked, r.Method+" "+r.Host+" "+r.Header.Get("Proxy-Authorization"))
		mu.Unlock()
		if strings.HasPrefix(r.Host, "blocked.") {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		company.ServeHTTP(w, r)
	}))
	defer outer.Close()

	var reached []string
	p := newProxy(func(host string, plain, ok bool) { reached = append(reached, fmt.Sprint(host, plain, ok)) })
	via, _ := url.Parse(outer.URL)
	via.User = url.UserPassword("me", "secret")
	p.upstream = http.ProxyURL(via)
	inner := httptest.NewServer(p)
	defer inner.Close()

	innerURL, _ := url.Parse(inner.URL)
	transport := &http.Transport{Proxy: http.ProxyURL(innerURL), TLSClientConfig: &tls.Config{InsecureSkipVerify: true}} // oopsdex:ignore the server of the test
	client := &http.Client{Transport: transport}
	for _, address := range []string{"https://api.shop.com/a", "http://api.shop.com/b"} {
		response, err := client.Get(address)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
	}
	if _, err := client.Get("https://blocked.shop.com"); err == nil {
		t.Error("a blocked address worked")
	}
	const login = " Basic bWU6c2VjcmV0"
	if want := []string{"CONNECT api.shop.com:443" + login, "GET api.shop.com" + login, "CONNECT blocked.shop.com:443" + login}; !slices.Equal(asked, want) {
		t.Errorf("the company's proxy got %q\nwant %q", asked, want)
	}
	if want := []string{"api.shop.com" + "false true", "api.shop.com" + "true true", "blocked.shop.com" + "false false"}; !slices.Equal(reached, want) {
		t.Errorf("saw %q, want %q", reached, want)
	}
}

func TestTunnelPort80(t *testing.T) {
	var saw string
	p := newProxy(func(host string, plain, ok bool) { saw = fmt.Sprint(host, " ", plain, ok) })
	p.dial, p.upstream = internet(t), direct
	server := httptest.NewServer(p)
	defer server.Close()
	if got := send(t, server.Listener.Addr().String(), "CONNECT shop.com:80 HTTP/1.1\r\nHost: shop.com:80\r\n\r\n"); got != "HTTP/1.1 200" {
		t.Errorf("answer %s", got)
	}
	if saw != "shop.com true true" {
		t.Errorf("saw %q", saw)
	}
}
