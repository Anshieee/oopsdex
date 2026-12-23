package watch

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"
)

// proxy sends the requests of the watched app to where they should go, and tells
// about each one. Encrypted requests stay encrypted: it only sees the host.
type proxy struct {
	saw func(host string, plain, reached bool)

	// upstream returns the proxy that this computer needs for a request, or nil.
	upstream func(*http.Request) (*url.URL, error)
	dial     func(ctx context.Context, network, address string) (net.Conn, error)

	plain *httputil.ReverseProxy
}

func newProxy(saw func(host string, plain, reached bool)) *proxy {
	dialer := net.Dialer{Timeout: 30 * time.Second}
	p := &proxy{saw: saw, upstream: http.ProxyFromEnvironment, dial: dialer.DialContext}
	p.plain = &httputil.ReverseProxy{
		Rewrite: func(*httputil.ProxyRequest) {}, // send it as it is
		Transport: &http.Transport{
			Proxy:              func(r *http.Request) (*url.URL, error) { return p.upstream(r) },
			DialContext:        func(ctx context.Context, n, a string) (net.Conn, error) { return p.dial(ctx, n, a) },
			DisableCompression: true, // the app gets exactly what the server sent
		},
		FlushInterval: -1, // pass on a stream at once
		ErrorLog:      log.New(io.Discard, "", 0),
		ModifyResponse: func(r *http.Response) error {
			p.saw(r.Request.URL.Hostname(), true, true)
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			p.saw(r.URL.Hostname(), true, false)
			refuse(w, r.URL.Host, err)
		},
	}
	return p
}

func (p *proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodConnect:
		p.tunnel(w, r)
	case r.URL.Scheme == "http" && r.URL.Host != "":
		p.plain.ServeHTTP(w, r)
	default:
		// Somebody opened the address of the proxy itself, for example a website in
		// the browser. It gets nothing.
		http.Error(w, "This is the proxy of oopsdex watch.", http.StatusBadRequest)
	}
}

func refuse(w http.ResponseWriter, host string, err error) {
	http.Error(w, fmt.Sprintf("oopsdex watch couldn't reach %s: %v", host, err), http.StatusBadGateway)
}

// tunnel connects the app to a server and passes on the bytes in both directions.
func (p *proxy) tunnel(w http.ResponseWriter, r *http.Request) {
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil {
		http.Error(w, "The address must have a port.", http.StatusBadRequest)
		return
	}
	server, err := p.connect(r)
	p.saw(host, port == "80", err == nil) // some tools use a tunnel for http:// too
	if err != nil {
		refuse(w, r.Host, err)
		return
	}
	defer server.Close()

	app, buffered, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return
	}
	defer app.Close()
	if _, err := io.WriteString(app, "HTTP/1.1 200 Connection established\r\n\r\n"); err != nil {
		return
	}
	done := make(chan struct{})
	go func() {
		io.Copy(server, buffered) // it may have sent the first bytes already
		closeWrite(server)
		close(done)
	}()
	io.Copy(app, server)
	closeWrite(app)
	<-done
}

// closeWrite says that no more bytes follow. The other direction stays open.
func closeWrite(c net.Conn) {
	if half, ok := c.(interface{ CloseWrite() error }); ok {
		half.CloseWrite()
	} else {
		c.Close()
	}
}

// connect opens a connection to the server that the app asked for, through the
// proxy of this computer if it needs one.
func (p *proxy) connect(r *http.Request) (net.Conn, error) {
	via, err := p.upstream(&http.Request{URL: &url.URL{Scheme: "https", Host: r.Host}})
	if err != nil {
		return nil, err
	}
	if via == nil {
		return p.dial(r.Context(), "tcp", r.Host)
	}
	if via.Scheme != "http" {
		return nil, fmt.Errorf("this computer uses a proxy of the kind %q, which oopsdex watch can't use", via.Scheme)
	}
	address := via.Host
	if via.Port() == "" {
		address = net.JoinHostPort(via.Hostname(), "80")
	}
	conn, err := p.dial(r.Context(), "tcp", address)
	if err != nil {
		return nil, err
	}
	ask := &http.Request{Method: http.MethodConnect, URL: &url.URL{Opaque: r.Host}, Host: r.Host, Header: http.Header{}}
	if via.User != nil {
		password, _ := via.User.Password()
		login := base64.StdEncoding.EncodeToString([]byte(via.User.Username() + ":" + password))
		ask.Header.Set("Proxy-Authorization", "Basic "+login)
	}
	conn.SetDeadline(time.Now().Add(30 * time.Second))
	if err := ask.Write(conn); err != nil {
		conn.Close()
		return nil, err
	}
	reader := bufio.NewReader(conn)
	answer, err := http.ReadResponse(reader, ask)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if answer.StatusCode != http.StatusOK {
		conn.Close()
		return nil, errors.New("the proxy of this computer said " + answer.Status)
	}
	conn.SetDeadline(time.Time{})
	return bufferedConn{conn, reader}, nil
}

// bufferedConn is a connection of which some bytes were read already.
type bufferedConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c bufferedConn) Read(b []byte) (int, error) { return c.reader.Read(b) }

func (c bufferedConn) CloseWrite() error {
	closeWrite(c.Conn)
	return nil
}
