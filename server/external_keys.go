package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	actool "github.com/Autumn-27/norma/tool"
)

// External API keys (Administration → External API keys). Each key is a
// secret setting: stored encrypted in the database (db/secrets.go), never written
// to a file and never sent back to the UI in clear text.

const settingShodanKey = "shodan_api_key"

// SetShodanKey stores (or clears, when empty) the Shodan API key.
func (m *Manager) SetShodanKey(key string) error {
	key = strings.TrimSpace(key)
	if err := m.pg.SetSetting(settingShodanKey, key); err != nil {
		return err
	}
	m.mu.Lock()
	m.shodanKey = key
	m.mu.Unlock()
	return nil
}

// ShodanKey returns the configured Shodan API key, or "" when none is set.
func (m *Manager) ShodanKey() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.shodanKey
}

// shodanHostDesc is shown to the model. Keep it accurate about the two sources.
const shodanHostDesc = "Shodan host lookup for one IPv4 or IPv6 address. With a Shodan API key configured under Administration → External API keys it uses the full Shodan API (ports, banners, vulns, services, org, location). Without a key it uses the free Shodan InternetDB (open ports, CPEs, hostnames, tags, known vulns; no banners). The result's \"source\" field says which one answered. Results describe the host's exposure at scan time, not the outcome of an attack."

// allAgentKeys mirrors the agents the other OSINT tools are bound to.
var allAgentKeys = []string{"mainagent", "planner", "goals", "worker", "reporter", "auto", "retester", "pentest"}

var shodanHTTP = &http.Client{Timeout: 20 * time.Second}

// shodanHostTool answers from the full Shodan API when a key is set, else from the
// free InternetDB. The key goes only into the outgoing URL; error text is redacted.
func (s *Server) shodanHostTool() actool.CoreTool {
	return wrTool("shodan_host", shodanHostDesc, objSchema(map[string]any{
		"ip": strParam("IPv4 or IPv6 address, e.g. 192.0.2.10"),
	}, "ip"), func(ctx context.Context, in json.RawMessage) (actool.Result, error) {
		var req struct {
			IP string `json:"ip"`
		}
		if err := json.Unmarshal(in, &req); err != nil {
			return actool.Errorf("invalid arguments"), nil
		}
		ip := net.ParseIP(strings.TrimSpace(req.IP))
		if ip == nil {
			return actool.Errorf("ip must be a valid IPv4 or IPv6 address"), nil
		}
		key := s.m.ShodanKey()
		source := "internetdb"
		target := "https://internetdb.shodan.io/" + ip.String()
		if key != "" {
			source = "shodan_api"
			target = "https://api.shodan.io/shodan/host/" + ip.String() + "?key=" + url.QueryEscape(key)
		}

		body, status, err := shodanGet(ctx, target)
		if err != nil {
			return actool.Errorf(fmt.Sprintf("shodan %s lookup failed: %s", source, redactKey(err.Error(), key))), nil
		}
		switch {
		case status == http.StatusNotFound:
			// No record for this address: a normal answer, not an error.
			out, _ := json.Marshal(map[string]any{"source": source, "ip": ip.String(), "found": false})
			return actool.Text(string(out)), nil
		case status == http.StatusUnauthorized || status == http.StatusForbidden:
			return actool.Errorf(fmt.Sprintf("shodan %s rejected the API key (HTTP %d); check it under Administration → External API keys", source, status)), nil
		case status != http.StatusOK:
			return actool.Errorf(fmt.Sprintf("shodan %s returned HTTP %d", source, status)), nil
		}
		if !json.Valid(body) {
			return actool.Errorf(fmt.Sprintf("shodan %s returned a non-JSON body", source)), nil
		}
		out, err := json.Marshal(struct {
			Source string          `json:"source"`
			IP     string          `json:"ip"`
			Found  bool            `json:"found"`
			Data   json.RawMessage `json:"data"`
		}{Source: source, IP: ip.String(), Found: true, Data: body})
		if err != nil {
			return actool.Errorf("shodan result encoding failed"), nil
		}
		return actool.Text(string(out)), nil
	})
}

func shodanGet(ctx context.Context, target string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("build request")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "ARTEX-OSINT/1.0")
	resp, err := shodanHTTP.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

// redactKey removes the API key from text that might be logged or shown.
func redactKey(text, key string) string {
	if key == "" {
		return text
	}
	text = strings.ReplaceAll(text, key, "[redacted]")
	return strings.ReplaceAll(text, url.QueryEscape(key), "[redacted]")
}

// seedShodanHostTool inserts the shodan_host row once. An existing row (possibly
// edited in the UI) is kept; the old shodan_internetdb tool is left untouched.
func (s *Server) seedShodanHostTool() {
	t := s.shodanHostTool()
	schema, err := json.Marshal(t.InputSchema())
	if err != nil {
		log.Printf("[shodan] schema: %v", err)
		return
	}
	agents, _ := json.Marshal(allAgentKeys)
	if err := s.m.pg.SeedTool("shodan_host", shodanHostDesc, schema, agents); err != nil {
		log.Printf("[shodan] seed tool: %v", err)
	}
}
