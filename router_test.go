package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testRules = `
# test routes
support = support-handler
code: = code-handler
code:go: = go-code-handler
default = fallback-handler
`

func mustRouter(t *testing.T) *Router {
	t.Helper()
	router, err := ParseRules(strings.NewReader(testRules))
	if err != nil {
		t.Fatalf("ParseRules() error = %v", err)
	}
	return router
}

func TestParseRulesSortsByPrefixLength(t *testing.T) {
	router := mustRouter(t)
	if len(router.rules) != 3 {
		t.Fatalf("got %d rules, want 3", len(router.rules))
	}
	if router.rules[0].Prefix != "code:go:" {
		t.Fatalf("first prefix = %q, want code:go:", router.rules[0].Prefix)
	}
}

func TestRouteUsesLongestPrefix(t *testing.T) {
	router := mustRouter(t)
	got := router.Route("code:go: write a test")
	if got.Handler != "go-code-handler" || got.Prefix != "code:go:" || !got.Matched {
		t.Fatalf("unexpected decision: %+v", got)
	}
	if got.Length != len("code:go: write a test") {
		t.Fatalf("length = %d", got.Length)
	}
}

func TestRouteFallsBack(t *testing.T) {
	router := mustRouter(t)
	got := router.Route("hello there")
	if got.Handler != "fallback-handler" || got.Matched || got.Prefix != "" {
		t.Fatalf("unexpected fallback: %+v", got)
	}
}

func TestHandlerReturnsDecision(t *testing.T) {
	router := mustRouter(t)
	var logs bytes.Buffer
	handler := newHandler(router, &logs)
	req := httptest.NewRequest(http.MethodPost, "/route", strings.NewReader(`{"prompt":"code: add tests"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var got Decision
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Handler != "code-handler" {
		t.Fatalf("handler = %q", got.Handler)
	}
	if !strings.Contains(logs.String(), `handler="code-handler"`) {
		t.Fatalf("log missing handler: %s", logs.String())
	}
}

func TestHandlerRejectsEmptyPrompt(t *testing.T) {
	router := mustRouter(t)
	handler := newHandler(router, &bytes.Buffer{})
	req := httptest.NewRequest(http.MethodPost, "/route", strings.NewReader(`{"prompt":""}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}
