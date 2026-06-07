package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Rule maps a prompt prefix to a handler name.
type Rule struct {
	Prefix  string
	Handler string
}

// Decision is the routing result returned by the HTTP API and the CLI.
type Decision struct {
	Prompt  string `json:"prompt"`
	Handler string `json:"handler"`
	Prefix  string `json:"prefix"`
	Length  int    `json:"length"`
	Matched bool   `json:"matched"`
}

// Router stores ordered rules and a fallback handler.
type Router struct {
	rules    []Rule
	fallback string
}

// ParseRules reads prefix = handler lines and validates the default route.
func ParseRules(r io.Reader) (*Router, error) {
	if r == nil {
		return nil, errors.New("nil rules reader")
	}
	scanner := bufio.NewScanner(r)
	router := &Router{}
	seen := make(map[string]bool)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		left, right, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: expected prefix = handler", lineNo)
		}
		prefix := strings.TrimSpace(left)
		handler := strings.TrimSpace(right)
		if prefix == "" {
			return nil, fmt.Errorf("line %d: prefix is required", lineNo)
		}
		if handler == "" {
			return nil, fmt.Errorf("line %d: handler is required", lineNo)
		}
		if prefix == "default" {
			if router.fallback != "" {
				return nil, fmt.Errorf("line %d: duplicate default", lineNo)
			}
			router.fallback = handler
			continue
		}
		if seen[prefix] {
			return nil, fmt.Errorf("line %d: duplicate prefix %q", lineNo, prefix)
		}
		seen[prefix] = true
		router.rules = append(router.rules, Rule{Prefix: prefix, Handler: handler})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if router.fallback == "" {
		return nil, errors.New("missing default route")
	}
	sort.Slice(router.rules, func(i, j int) bool {
		return len(router.rules[i].Prefix) > len(router.rules[j].Prefix)
	})
	return router, nil
}

// Route chooses the longest matching prefix, then the fallback handler.
func (r *Router) Route(prompt string) Decision {
	decision := Decision{Prompt: prompt, Length: len(prompt)}
	for _, rule := range r.rules {
		if strings.HasPrefix(prompt, rule.Prefix) {
			decision.Handler = rule.Handler
			decision.Prefix = rule.Prefix
			decision.Matched = true
			return decision
		}
	}
	decision.Handler = r.fallback
	return decision
}

func loadRouter(path string) (*Router, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseRules(f)
}
