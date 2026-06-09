package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const usageText = `prouter routes prompt requests to named handlers.

Usage:
  prouter serve --rules routes.ini [--addr 127.0.0.1:8080]
  prouter route --rules routes.ini --prompt "text"
`

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "prouter:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText)
		return errors.New("missing command")
	}
	switch args[0] {
	case "serve":
		return runServe(args[1:], stdout, stderr)
	case "route":
		return runRoute(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return nil
	default:
		fmt.Fprint(stderr, usageText)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runServe(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rulesPath := fs.String("rules", "routes.ini", "path to route rules")
	addr := fs.String("addr", "127.0.0.1:8080", "listen address")
	if err := fs.Parse(args); err != nil {
		return err
	}
	router, err := loadRouter(*rulesPath)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              *addr,
		Handler:           newHandler(router, stdout),
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Fprintf(stdout, "prouter listening on %s\n", *addr)
	return srv.ListenAndServe()
}

func runRoute(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("route", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rulesPath := fs.String("rules", "routes.ini", "path to route rules")
	prompt := fs.String("prompt", "", "prompt text")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *prompt == "" {
		return errors.New("--prompt is required")
	}
	router, err := loadRouter(*rulesPath)
	if err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(router.Route(*prompt))
}

func newHandler(router *Router, log io.Writer) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "text/plain; charset=utf-8")
		io.WriteString(w, "ok\n")
	})
	mux.HandleFunc("/route", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Prompt string `json:"prompt"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := decoder.Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if req.Prompt == "" {
			http.Error(w, "prompt is required", http.StatusBadRequest)
			return
		}
		decision := router.Route(req.Prompt)
		w.Header().Set("content-type", "application/json")
		if err := json.NewEncoder(w).Encode(decision); err != nil {
			fmt.Fprintf(log, "encode error: %v\n", err)
			return
		}
		fmt.Fprintf(log, "route prompt=%q handler=%q prefix=%q matched=%t\n",
			decision.Prompt, decision.Handler, decision.Prefix, decision.Matched)
	})
	return mux
}
