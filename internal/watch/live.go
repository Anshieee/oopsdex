package watch

import (
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// Live is what an app did while it ran.
type Live struct {
	Addresses []Address
	CodeRead  bool // whether the places in the code are known
	Stopped   bool // by the user, for example with Ctrl+C
	ExitCode  int  // of the app
}

// Command starts an app and watches which outside addresses it and its packages
// contact. It returns when the app ends. Each address is given to onNew once, at the
// moment of the first connection. root is the folder with the code of the app.
//
// The app is told to send its requests through a proxy in this program. Most tools
// do that, but not all, and nothing forces them. So this can miss requests.
func Command(cmd *exec.Cmd, root string, services []handbook.Service, onNew func(Address)) (Live, error) {
	seen := &recorder{services: services, index: map[string]int{}, onNew: onNew}
	return run(cmd, root, seen, newProxy(seen.saw))
}

func run(cmd *exec.Cmd, root string, seen *recorder, proxy http.Handler) (Live, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0") // only this computer can use it
	if err != nil {
		return Live{}, err
	}
	server := &http.Server{
		Handler:           proxy,
		ReadHeaderTimeout: 30 * time.Second,
		ErrorLog:          log.New(io.Discard, "", 0),
	}
	go server.Serve(listener)
	defer server.Close()

	cmd.Env = proxyEnv(cmd.Environ(), "http://"+listener.Addr().String())

	// The terminal sends Ctrl+C to the app too. This program must stay to show the
	// result, so it only takes notes. Other signals reach only this program.
	signals := make(chan os.Signal, 8)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)

	if err := cmd.Start(); err != nil {
		return Live{}, err
	}
	code := make(chan Report, 1)
	go func() {
		defer close(code)
		if report, err := Project(root, seen.services); err == nil && report.Files > 0 {
			code <- report
		}
	}()
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()

	var live Live
	for running := true; running; {
		select {
		case s := <-signals:
			live.Stopped = true
			if s != os.Interrupt {
				cmd.Process.Signal(s)
			}
		case <-ended: // the exit code says the rest
			running = false
		}
	}
	live.ExitCode = cmd.ProcessState.ExitCode()
	live.Addresses = seen.result()
	select {
	case report, ok := <-code:
		live.CodeRead = ok
		addPlaces(live.Addresses, report)
	case <-time.After(3 * time.Second): // a very large folder
	}
	return live, nil
}

// proxyEnv returns the settings that make most tools use a proxy.
func proxyEnv(env []string, address string) []string {
	var out []string
	for _, v := range env {
		name, _, _ := strings.Cut(v, "=")
		switch strings.ToUpper(name) {
		case "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY", "NODE_USE_ENV_PROXY":
			// Our proxy uses the ones of this computer itself.
		default:
			out = append(out, v)
		}
	}
	const local = "localhost,127.0.0.1,::1"
	return append(out,
		"HTTP_PROXY="+address, "http_proxy="+address,
		"HTTPS_PROXY="+address, "https_proxy="+address,
		"NO_PROXY="+local, "no_proxy="+local,
		"NODE_USE_ENV_PROXY=1", // Node.js 22.21 and 24 or newer
	)
}

// recorder keeps the addresses that were contacted. Many requests can come at once.
type recorder struct {
	services []handbook.Service
	onNew    func(Address)

	mu        sync.Mutex
	index     map[string]int // the position in addresses
	addresses []Address
}

func (r *recorder) saw(host string, plain, reached bool) {
	address, ok := judgeLive(found{host: strings.ToLower(strings.TrimSuffix(host, ".")), plain: plain}, r.services)
	if !ok {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	i, known := r.index[address.Name]
	if !known {
		i = len(r.addresses)
		r.index[address.Name] = i
		r.addresses = append(r.addresses, address)
		r.onNew(address)
	}
	r.addresses[i].Connections++
	if reached {
		r.addresses[i].Reached = true
	}
}

func (r *recorder) result() []Address {
	r.mu.Lock()
	defer r.mu.Unlock()
	list := slices.Clone(r.addresses)
	sortAddresses(list)
	return list
}

// addPlaces adds where the code mentions the addresses.
func addPlaces(addresses []Address, code Report) {
	for i := range addresses {
		host := strings.TrimPrefix(addresses[i].Name, "http://")
		for _, c := range code.Addresses {
			name := strings.TrimPrefix(c.Name, "http://")
			end, any := strings.CutPrefix(name, "*")
			if name == host || any && strings.HasSuffix(host, end) {
				addresses[i].Places = append(addresses[i].Places, c.Places...)
			}
		}
	}
}
