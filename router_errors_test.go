package main

import (
	"strings"
	"testing"
)

func TestParseRulesRejectsMissingDefault(t *testing.T) {
	_, err := ParseRules(strings.NewReader("code: = code-handler\n"))
	if err == nil {
		t.Fatal("ParseRules() error = nil, want missing default")
	}
}

func TestParseRulesRejectsDuplicatePrefix(t *testing.T) {
	rules := "code: = one\ncode: = two\ndefault = fallback\n"
	_, err := ParseRules(strings.NewReader(rules))
	if err == nil {
		t.Fatal("ParseRules() error = nil, want duplicate prefix")
	}
}
