// Website turns the handbook into a website, with one page per error and security
// check. Run it from the main folder:
//
//	go run ./website          writes the website into website/public
//	go run ./website -serve   also shows it on http://localhost:8080
//	go run ./website -online  also asks GitHub for the newest version and the contributors
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	address := flag.String("url", "https://ultradevx.github.io/oopsdex/", "the address of the website, with / at the end")
	serve := flag.Bool("serve", false, "show the website on http://localhost:8080")
	online := flag.Bool("online", false, "also ask GitHub for the newest version and the contributors")
	flag.Parse()
	if *serve {
		*address = "http://localhost:8080/"
	}
	if err := run(*address, *online, *serve); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(address string, online, serve bool) error {
	out := filepath.Join("website", "public")
	s, err := load(os.DirFS("."), address)
	if err != nil {
		return err
	}
	if online {
		if err := s.addOnline(); err != nil {
			return err
		}
	}
	if s.program, err = buildProgram(); err != nil {
		return err
	}
	files, err := s.build()
	if err != nil {
		return err
	}
	// Pages of deleted entries must not stay.
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	for name, data := range files {
		file := filepath.Join(out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(file, data, 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("Wrote %d files into %s\n", len(files), out)
	if !serve {
		return nil
	}
	fmt.Println("Open", address)
	return http.ListenAndServe("localhost:8080", http.FileServer(http.Dir(out)))
}
