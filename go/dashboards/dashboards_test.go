package dashboards_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type dashboardFile struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Data        json.RawMessage `json:"data"`
	Tiles       []dashboardTile `json:"tiles"`
	Searches    []dashSearch    `json:"searches"`
}

type dashboardData struct {
	Tiles    []dashboardTile `json:"tiles"`
	Searches []dashSearch    `json:"searches"`
}

type dashboardTile struct {
	Title         string `json:"title"`
	Renderer      string `json:"renderer"`
	SearchesIndex int    `json:"searchesIndex"`
}

type dashSearch struct {
	Alias        string `json:"alias"`
	Query        string `json:"query"`
	SearchString string `json:"searchString"`
}

func (s dashSearch) queryText() string {
	if strings.TrimSpace(s.Query) != "" {
		return s.Query
	}
	return s.SearchString
}

func TestNetworkFirewallDashboard(t *testing.T) {
	path := filepath.Join("..", "..", "gravwell", "dashboards", "network-firewall.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	// Privacy check: reject hardcoded RFC 1918 private IPv4 addresses.
	privateIPRe := regexp.MustCompile(`\b(?:10\.\d{1,3}\.\d{1,3}\.\d{1,3}|172\.(?:1[6-9]|2\d|3[01])\.\d{1,3}\.\d{1,3}|192\.168\.\d{1,3}\.\d{1,3})\b`)
	if match := privateIPRe.FindString(string(raw)); match != "" {
		t.Errorf("found hardcoded private IP %q in %s; replace with placeholder or dynamic filter", match, path)
	}

	trimmed := bytes.TrimSpace(raw)
	var dash dashboardFile
	if bytes.HasPrefix(trimmed, []byte("[")) {
		var list []dashboardFile
		if err := json.Unmarshal(trimmed, &list); err != nil {
			t.Fatalf("unmarshal dashboard array: %v", err)
		}
		if len(list) == 0 {
			t.Fatalf("expected at least one dashboard in %s", path)
		}
		dash = list[0]
	} else {
		if err := json.Unmarshal(trimmed, &dash); err != nil {
			t.Fatalf("unmarshal dashboard object: %v", err)
		}
	}

	if len(dash.Data) > 0 {
		dataBytes := bytes.TrimSpace(dash.Data)
		if bytes.HasPrefix(dataBytes, []byte(`"`)) {
			var inner string
			if err := json.Unmarshal(dataBytes, &inner); err != nil {
				t.Fatalf("unquote dashboard data: %v", err)
			}
			dataBytes = []byte(inner)
		}
		var dd dashboardData
		if err := json.Unmarshal(dataBytes, &dd); err != nil {
			t.Fatalf("unmarshal dashboard data: %v", err)
		}
		if len(dd.Tiles) > 0 {
			dash.Tiles = dd.Tiles
		}
		if len(dd.Searches) > 0 {
			dash.Searches = dd.Searches
		}
	}

	if strings.TrimSpace(dash.Name) == "" {
		t.Errorf("dashboard name is empty in %s", path)
	}

	const wantTiles = 4
	if len(dash.Tiles) != wantTiles {
		t.Fatalf("got %d tiles, want %d", len(dash.Tiles), wantTiles)
	}
	if len(dash.Searches) == 0 {
		t.Fatalf("expected dashboard searches in %s, got 0", path)
	}

	for i, tile := range dash.Tiles {
		if strings.TrimSpace(tile.Title) == "" {
			t.Errorf("tile[%d] has an empty title", i)
		}
		if strings.TrimSpace(tile.Renderer) == "" {
			t.Errorf("tile[%d] (%q) has an empty renderer", i, tile.Title)
		}
		if tile.SearchesIndex < 0 || tile.SearchesIndex >= len(dash.Searches) {
			t.Errorf("tile[%d] (%q) references out-of-range searchesIndex %d (have %d searches)", i, tile.Title, tile.SearchesIndex, len(dash.Searches))
		}
	}

	axRe := regexp.MustCompile(`\bax\b`)
	inlineRegexRe := regexp.MustCompile(`\|\s*regex\b`)

	for i, s := range dash.Searches {
		q := strings.TrimSpace(s.queryText())
		if q == "" {
			t.Errorf("search[%d] has an empty query", i)
			continue
		}
		if !strings.Contains(q, "tag=unifi-cef") {
			t.Errorf("search[%d] missing tag=unifi-cef: %s", i, q)
		}
		if !axRe.MatchString(q) {
			t.Errorf("search[%d] does not use ax auto-extractor: %s", i, q)
		}
		if inlineRegexRe.MatchString(q) {
			t.Errorf("search[%d] contains inline regex module (should rely on ax): %s", i, q)
		}
	}
}
