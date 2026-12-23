// Package outage finds the cloud services a project depends on (scan.go) and
// asks their public status pages whether they are down.
package outage

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"sync"
	"time"
)

// Result is what we found for one service.
type Result struct {
	Name        string
	Indicator   string // none, minor, major, critical, or error
	Description string
	Reason      string // why this service was included (scan only)
}

// statusResponse matches the JSON returned by Statuspage-style status pages.
type statusResponse struct {
	Status struct {
		Indicator   string `json:"indicator"`
		Description string `json:"description"`
	} `json:"status"`
}

var client = &http.Client{Timeout: 10 * time.Second}

func checkOne(s Service) Result {
	resp, err := client.Get(s.Page + "/api/v2/status.json")
	if err != nil {
		return Result{Name: s.Name, Indicator: "error", Description: "could not reach status page"}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Result{Name: s.Name, Indicator: "error", Description: "status page answered " + resp.Status}
	}

	var data statusResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil || data.Status.Indicator == "" {
		return Result{Name: s.Name, Indicator: "error", Description: "could not read status"}
	}
	return Result{Name: s.Name, Indicator: data.Status.Indicator, Description: data.Status.Description}
}

// Check checks every service at the same time, so it stays fast.
func Check(list []Detection) []Result {
	results := make([]Result, len(list))
	var wg sync.WaitGroup
	for i, d := range list {
		wg.Add(1)
		go func(i int, d Detection) {
			defer wg.Done()
			results[i] = checkOne(d.Service)
			results[i].Reason = d.Reason
		}(i, d)
	}
	wg.Wait()
	return results
}

// AllServices wraps every known service as a Detection with no reason.
func AllServices() []Detection {
	list := make([]Detection, len(services))
	for i, s := range services {
		list[i] = Detection{Service: s}
	}
	return list
}

func icon(indicator string) string {
	switch indicator {
	case "none":
		return "[OK]  "
	case "minor":
		return "[WARN]"
	case "error":
		return "[??]  "
	default:
		return "[DOWN]"
	}
}

// Print shows the results and reports whether a service is down.
func Print(w io.Writer, results []Result) (anyDown bool) {
	for _, r := range results {
		fmt.Fprintf(w, "%s %-20s %s\n", icon(r.Indicator), r.Name, r.Description)
		if r.Indicator == "major" || r.Indicator == "critical" {
			anyDown = true
		}
	}
	return anyDown
}

var page = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>Oopsdex</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="refresh" content="60">
<style>
 body{font-family:system-ui,sans-serif;background:#0f1115;color:#e6e6e6;max-width:680px;margin:40px auto;padding:0 16px}
 h1{font-size:22px;margin-bottom:4px} .sub{color:#999;font-size:13px;margin-bottom:20px}
 .card{display:flex;justify-content:space-between;gap:12px;padding:14px 18px;margin:8px 0;border-radius:10px;background:#1a1d24}
 .why{display:block;color:#888;font-size:12px;font-weight:normal;margin-top:3px}
 .none{border-left:6px solid #2ecc71} .minor{border-left:6px solid #f1c40f}
 .major,.critical{border-left:6px solid #e74c3c} .error{border-left:6px solid #888}
</style></head><body>
<h1>Oopsdex</h1>
<div class="sub">{{.Title}} · refreshes every 60 seconds</div>
{{range .Results}}<div class="card {{.Indicator}}"><b>{{.Name}}{{if .Reason}}<span class="why">{{.Reason}}</span>{{end}}</b><span>{{.Description}}</span></div>
{{else}}<p>No services detected in this project.</p>{{end}}
</body></html>`))

// Serve runs the dashboard. It listens on this computer only, not the network.
func Serve(title string, list []Detection, stdout io.Writer) error {
	const addr = "localhost:8080"
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		page.Execute(w, map[string]any{"Title": title, "Results": Check(list)})
	})
	fmt.Fprintf(stdout, "Dashboard running at http://%s  (Ctrl+C to stop)\n", addr)
	return http.ListenAndServe(addr, mux)
}
