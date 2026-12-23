package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/watch"
)

// newServiceURL explains how to add a service to the handbook.
const newServiceURL = "https://github.com/ultradevx/oopsdex/blob/main/CONTRIBUTING.md#adding-a-service"

func printWatch(w io.Writer, r watch.Report) {
	fmt.Fprintf(w, "Read %s and found %s.\n", plural(r.Files, "file"), count(len(r.Addresses), "outside address", "outside addresses"))
	fmt.Fprintln(w, "Tests, documentation, installed packages and links to click are left out.")

	group := func(g watch.Group, title string) {
		first := true
		for _, a := range r.Addresses {
			if a.Group != g {
				continue
			}
			if first {
				fmt.Fprintf(w, "\n%s\n", title)
				first = false
			}
			printAddress(w, a)
		}
	}
	group(watch.Suspect, "⚠️  Look at these")
	group(watch.Unknown, "❔ Do you know these?")
	group(watch.Known, "✅ Known")

	fmt.Fprintln(w)
	if len(r.Unread) > 0 {
		fmt.Fprintf(w, "Couldn't read %s, for example %s.\n", plural(len(r.Unread), "file or folder"), printable(r.Unread[0]))
	}
	if len(r.Built) > 0 {
		fmt.Fprintf(w, "%s put together while the app runs, so Oopsdex can't show them,\nfor example in %s:%d.\n",
			count(len(r.Built), "address is", "addresses are"), printable(r.Built[0].File), r.Built[0].Line)
	}
	fmt.Fprintln(w, "\"Known\" says who runs the service, not that the request is fine. Oopsdex reads only")
	fmt.Fprintln(w, "your own code, and it can miss an address that somebody hides on purpose.")
	if slices.ContainsFunc(r.Addresses, func(a watch.Address) bool { return a.Service == nil }) {
		fmt.Fprintf(w, "Is one of them a public service? Add it for everybody: %s\n", newServiceURL)
	}
}

func printAddress(w io.Writer, a watch.Address) {
	fmt.Fprintf(w, "   %s", a.Name)
	if a.Service != nil {
		fmt.Fprintf(w, "  (%s: %s)", a.Service.Title, a.Service.About)
	}
	fmt.Fprintln(w)
	if a.Reason != "" {
		fmt.Fprintf(w, "     %s\n", a.Reason)
	} else if a.Service != nil && a.Service.Shared {
		fmt.Fprintln(w, "     Anybody can get an address or an account there. Check that this one is yours.")
	}
	const most = 3 // places for one address; --json has all
	for i, p := range a.Places {
		if i == most {
			fmt.Fprintf(w, "     … and %s (--json shows all)\n", plural(len(a.Places)-i, "more place"))
			break
		}
		fmt.Fprintf(w, "     %s:%d\n", printable(p.File), p.Line)
	}
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return thousands(n) + " " + many
}

func printService(w io.Writer, s *handbook.Service) {
	fmt.Fprintf(w, "%s\n(%s)\n\n", s.Title, s.ID)
	fmt.Fprintf(w, "   For:       %s\n   Addresses: %s\n", s.About, strings.Join(s.Hosts, ", "))
	if s.Warning != "" {
		fmt.Fprintf(w, "\n   ⚠️  %s\n", s.Warning)
	}
	if s.Shared {
		fmt.Fprintln(w, "\n   Anybody can get an address or an account there.")
	}
	fmt.Fprintln(w, "\n   More:")
	printIndented(w, strings.Join(s.Links, "\n"))
}

// jsonAddress is the --json format of watch. Other tools depend on it: add
// fields freely, but don't rename or remove any.
type jsonAddress struct {
	Address string      `json:"address"`
	Group   string      `json:"group"` // "look", "unknown" or "known"
	Reason  string      `json:"reason,omitempty"`
	ID      string      `json:"id,omitempty"` // of the service
	Service string      `json:"service,omitempty"`
	Shared  bool        `json:"shared,omitempty"`
	Places  []jsonPlace `json:"places"`
}

type jsonPlace struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

func printWatchJSON(w io.Writer, r watch.Report) error {
	list := []jsonAddress{} // so that nothing found prints [], not null
	for _, a := range r.Addresses {
		j := jsonAddress{Address: a.Name, Group: string(a.Group), Reason: a.Reason}
		if a.Service != nil {
			j.ID, j.Service, j.Shared = a.Service.ID, a.Service.Title, a.Service.Shared
		}
		for _, p := range a.Places {
			j.Places = append(j.Places, jsonPlace(p))
		}
		list = append(list, j)
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(list)
}
