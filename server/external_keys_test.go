package server

import (
	"net/url"
	"strings"
	"testing"
)

func TestRedactKeyRemovesSecretFromErrors(t *testing.T) {
	const key = "abc+def/123"
	raw := "Get https://api.shodan.io/shodan/host/1.2.3.4?key=" + url.QueryEscape(key) + ": timeout"
	got := redactKey(raw, key)
	if strings.Contains(got, key) || strings.Contains(got, url.QueryEscape(key)) {
		t.Fatalf("secret leaked: %q", got)
	}
}

func TestRedactKeyNoKeyIsNoop(t *testing.T) {
	const raw = "plain error"
	if got := redactKey(raw, ""); got != raw {
		t.Fatalf("got %q", got)
	}
}
