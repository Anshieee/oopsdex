package dashboard

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/ultradevx/oopsdex/internal/requests"
)

// noApp explains the tab when the dashboard was started without an app.
var noApp = Tab{notes: []block{
	{heading, "See what your browser sends to your app, and what it answers"},
	{paragraphs, "Start your app as usual. Then close this dashboard with q and start it again with the port of your app, which is the number at the end of its address:\n\n" +
		"`oopsdex dashboard --app 8000`"},
	{gap, ""},
	{remark, "Passwords, tokens and cookies are hidden, and nothing is saved."},
}}

// requestsTab lists the requests, the newest first.
func requestsTab(r *requests.Recorder) Tab {
	list, leftOut := r.List()
	address := fmt.Sprintf("http://localhost:%d", r.Port)
	var tab Tab
	for _, e := range list {
		tab.items = append(tab.items, requestItem(e))
	}
	if len(list) == 0 {
		tab.notes = []block{
			{heading, "Open this address in your browser"},
			{place, address},
			{gap, ""},
			{paragraphs, fmt.Sprintf("It shows your app from port %d. Use your app there, and each request appears here.", r.AppPort)},
		}
	} else {
		tab.notes = []block{{gap, ""}, {remark, fmt.Sprintf("Only requests to %s are shown, the newest %d.", address, requests.Keep)}}
	}
	if leftOut > 0 {
		tab.notes = append(tab.notes, block{remark, plural(leftOut, "script or image") + " and similar" + isOrAre(leftOut) + " left out."})
	}
	return tab
}

func requestItem(e requests.Exchange) item {
	it := item{id: strconv.Itoa(e.ID), title: e.Method + " " + e.URL, dot: green}
	switch {
	case e.Status >= 500 || e.Problem != "":
		it.dot = red
	case e.Status >= 400:
		it.dot = yellow
	case !e.Done:
		it.dot = faint
	}

	status := "waiting for the answer"
	if e.Status > 0 {
		status = fmt.Sprintf("%d %s", e.Status, http.StatusText(e.Status))
	} else if e.Done {
		status = "no answer"
	}
	it.facts = []string{status, e.Start.Format("15:04:05")}
	if e.Done {
		it.facts = append(it.facts, duration(e.Duration), size(e.Response.Size))
	} else if e.Status > 0 {
		it.facts = append(it.facts, "still open")
	}

	add := func(name string, m requests.Message) {
		if m.Body == "" && m.Note == "" {
			return
		}
		it.detail = append(it.detail, block{heading, name})
		if m.Body != "" {
			it.detail = append(it.detail, block{source, m.Body})
		}
		if m.Note != "" {
			it.detail = append(it.detail, block{remark, m.Note})
		}
		it.detail = append(it.detail, block{gap, ""})
	}
	if e.Problem != "" {
		it.detail = append(it.detail, block{paragraphs, e.Problem}, block{gap, ""})
	}
	if !e.Done {
		it.detail = append(it.detail, block{remark, "The content appears here when the answer is complete."})
		return it
	}
	add("Request", e.Request)
	add("Answer", e.Response)
	for _, side := range []struct {
		name string
		m    requests.Message
	}{{"Request headers", e.Request}, {"Answer headers", e.Response}} {
		if len(side.m.Headers) > 0 {
			it.detail = append(it.detail, block{heading, side.name})
			for _, h := range side.m.Headers {
				it.detail = append(it.detail, block{source, h})
			}
			it.detail = append(it.detail, block{gap, ""})
		}
	}
	it.detail = append(it.detail, block{remark, "Oopsdex hides what it recognizes as a password, token or cookie. It can't know every secret, so look before you share this screen."})
	return it
}

func duration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%d ms", max(1, d.Milliseconds()))
	}
	return fmt.Sprintf("%.1f s", d.Seconds())
}

func size(bytes int64) string {
	switch {
	case bytes < 1<<10:
		return plural(int(bytes), "byte")
	case bytes < 1<<20:
		return fmt.Sprintf("%.1f KB", float64(bytes)/(1<<10))
	}
	return fmt.Sprintf("%.1f MB", float64(bytes)/(1<<20))
}
