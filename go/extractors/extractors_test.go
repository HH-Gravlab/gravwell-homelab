package extractors_test

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

type extraction struct {
	Name   string   `toml:"name"`
	Desc   string   `toml:"desc"`
	Tags   []string `toml:"tags"`
	Tag    string   `toml:"tag"`
	Module string   `toml:"module"`
	Args   string   `toml:"args"`
	Params string   `toml:"params"`
}

type extractionFile struct {
	Extraction []extraction `toml:"extraction"`
	// Fallback if a single-extractor export omits the [[extraction]] header.
	Name   string   `toml:"name"`
	Desc   string   `toml:"desc"`
	Tags   []string `toml:"tags"`
	Tag    string   `toml:"tag"`
	Module string   `toml:"module"`
	Args   string   `toml:"args"`
	Params string   `toml:"params"`
}

var (
	extractorsDir = filepath.Join("..", "..", "gravwell", "extractors")
	samplesDir    = filepath.Join("..", "..", "samples")
)

func loadExtractors(t *testing.T, path string) []extraction {
	t.Helper()

	var cfg extractionFile
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	if len(cfg.Extraction) > 0 {
		return cfg.Extraction
	}
	if cfg.Params != "" {
		return []extraction{{
			Name:   cfg.Name,
			Desc:   cfg.Desc,
			Tags:   cfg.Tags,
			Tag:    cfg.Tag,
			Module: cfg.Module,
			Args:   cfg.Args,
			Params: cfg.Params,
		}}
	}
	t.Fatalf("no [[extraction]] blocks found in %s", path)
	return nil
}

func loadSingleRegex(t *testing.T, tomlFile string) *regexp.Regexp {
	t.Helper()

	path := filepath.Join(extractorsDir, tomlFile)
	exts := loadExtractors(t, path)
	if len(exts) != 1 {
		t.Fatalf("%s: expected 1 extraction block, got %d", tomlFile, len(exts))
	}
	if exts[0].Module != "regex" {
		t.Fatalf("%s: expected module \"regex\", got %q", tomlFile, exts[0].Module)
	}
	re, err := regexp.Compile(exts[0].Params)
	if err != nil {
		t.Fatalf("%s: invalid RE2 pattern: %v", tomlFile, err)
	}
	return re
}

func readSampleLines(t *testing.T, path string) []string {
	t.Helper()

	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open sample %s: %v", path, err)
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan sample %s: %v", path, err)
	}
	if len(lines) == 0 {
		t.Fatalf("sample file %s contains no non-empty lines", path)
	}
	return lines
}

func namedGroups(re *regexp.Regexp, line string) (map[string]string, bool) {
	match := re.FindStringSubmatch(line)
	if match == nil {
		return nil, false
	}
	groups := make(map[string]string, len(match))
	for i, name := range re.SubexpNames() {
		if i > 0 && name != "" {
			groups[name] = match[i]
		}
	}
	return groups, true
}

func requireNonEmpty(t *testing.T, file string, lineNum int, groups map[string]string, keys ...string) {
	t.Helper()
	for _, k := range keys {
		if groups[k] == "" {
			t.Errorf("%s:%d: expected non-empty capture group %q", file, lineNum, k)
		}
	}
}

func TestExtractorTOMLValidity(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(extractorsDir, "*.toml"))
	if err != nil {
		t.Fatalf("glob extractors: %v", err)
	}
	if len(files) < 2 {
		t.Fatalf("expected at least 2 .toml files in %s, found %d", extractorsDir, len(files))
	}

	for _, path := range files {
		base := filepath.Base(path)
		exts := loadExtractors(t, path)
		for _, ext := range exts {
			if strings.TrimSpace(ext.Name) == "" {
				t.Errorf("%s: extraction name is empty", base)
			}
			if ext.Module != "regex" {
				t.Errorf("%s (%s): expected module \"regex\", got %q", base, ext.Name, ext.Module)
			}
			if len(ext.Tags) == 0 && strings.TrimSpace(ext.Tag) == "" {
				t.Errorf("%s (%s): must specify at least one tag", base, ext.Name)
			}
			if strings.TrimSpace(ext.Params) == "" {
				t.Errorf("%s (%s): params regex is empty", base, ext.Name)
				continue
			}

			re, err := regexp.Compile(ext.Params)
			if err != nil {
				t.Errorf("%s (%s): RE2 compile failed: %v", base, ext.Name, err)
				continue
			}

			seen := make(map[string]bool)
			namedCount := 0
			for _, name := range re.SubexpNames() {
				if name == "" {
					continue
				}
				namedCount++
				if seen[name] {
					t.Errorf("%s (%s): duplicate capture group name %q", base, ext.Name, name)
				}
				seen[name] = true
			}
			if namedCount == 0 {
				t.Errorf("%s (%s): regex defines no named capture groups", base, ext.Name)
			}
		}
	}
}

func TestUnifiCEFExtractorSamples(t *testing.T) {
	re := loadSingleRegex(t, "unifi-cef.toml")
	samplePath := filepath.Join(samplesDir, "unifi-cef.log.example")
	lines := readSampleLines(t, samplePath)

	var securityCount, clientCount int
	for i, line := range lines {
		lineNum := i + 1
		g, ok := namedGroups(re, line)
		if !ok {
			t.Errorf("unifi-cef.log.example:%d: did not match pattern:\n  %s", lineNum, line)
			continue
		}

		requireNonEmpty(t, "unifi-cef.log.example", lineNum, g,
			"gateway", "sig_id", "event_name", "severity", "category", "unifi_host", "utc_time", "msg",
		)

		switch g["category"] {
		case "Security":
			securityCount++
			requireNonEmpty(t, "unifi-cef.log.example", lineNum, g,
				"proto", "action", "policy_name", "policy_type", "direction", "in_iface", "out_iface", "src_ip", "dst_zone",
			)
		case "Client Devices":
			clientCount++
			requireNonEmpty(t, "unifi-cef.log.example", lineNum, g,
				"client_alias", "client_host", "client_ip", "client_mac", "wifi_channel", "ssid",
			)
			switch g["sig_id"] {
			case "400":
				requireNonEmpty(t, "unifi-cef.log.example", lineNum, g, "ap_name", "ap_ip", "rssi")
			case "401":
				requireNonEmpty(t, "unifi-cef.log.example", lineNum, g, "last_ap_name", "last_ap_ip", "last_rssi", "duration", "usage_down", "usage_up")
			case "402":
				requireNonEmpty(t, "unifi-cef.log.example", lineNum, g, "ap_name", "last_ap_name", "rssi", "last_rssi")
			}
		}
	}

	t.Logf("matched %d unifi-cef sample lines (%d Security, %d Client Devices)", len(lines), securityCount, clientCount)
}

func TestUnifiCEFExtractorICMPNoPorts(t *testing.T) {
	re := loadSingleRegex(t, "unifi-cef.toml")

	// Scrubbed synthetic ICMP event with no spt= or dpt= fields.
	icmpLine := "Dec 28 18:15:00 Cloud-Gateway-Ultra CEF:0|Ubiquiti|UniFi Network|11.1.65|201|Threat Detected and Blocked|7|" +
		"UNIFIcategory=Security UNIFIhost=host-15 proto=ICMP act=blocked app=Other UNIFIrisk=low " +
		"UNIFIpolicyName=Block External ICMP UNIFIpolicyType=Firewall UNIFIdirection=incoming " +
		"deviceInboundInterface=Internet 1 deviceOutboundInterface=Default " +
		"UNIFIdeviceMac=02:00:00:00:00:01 UNIFIdeviceName=host-15 UNIFIdeviceModel=UCG-Ultra " +
		"UNIFIdeviceIp=192.0.2.1 UNIFIdeviceVersion=6.0.19 src=203.0.113.99 dst=192.0.2.10 " +
		"UNIFIsrcZone=External UNIFIsrcRegion=US UNIFIdstZone=Internal " +
		"UNIFIutcTime=2026-12-29T01:15:00.000Z msg=ICMP probe from 203.0.113.99 blocked."

	g, ok := namedGroups(re, icmpLine)
	if !ok {
		t.Fatalf("ICMP security event failed to match unifi-cef.toml pattern")
	}

	want := map[string]string{
		"proto":    "ICMP",
		"action":   "blocked",
		"src_ip":   "203.0.113.99",
		"dst_ip":   "192.0.2.10",
		"src_port": "",
		"dst_port": "",
	}
	for k, wantVal := range want {
		if g[k] != wantVal {
			t.Errorf("ICMP group %q = %q, want %q", k, g[k], wantVal)
		}
	}
}

func TestSyslogPvedaemonExtractorSamples(t *testing.T) {
	re := loadSingleRegex(t, "syslog-pvedaemon.toml")

	sampleFiles := []string{filepath.Join(samplesDir, "syslog.log.example")}
	pveSample := filepath.Join(samplesDir, "pvedaemon.log.example")
	if _, err := os.Stat(pveSample); err == nil {
		sampleFiles = append(sampleFiles, pveSample)
	}

	var totalLines, pveCount int
	for _, samplePath := range sampleFiles {
		base := filepath.Base(samplePath)
		lines := readSampleLines(t, samplePath)
		for i, line := range lines {
			lineNum := i + 1
			totalLines++
			g, ok := namedGroups(re, line)
			if !ok {
				t.Errorf("%s:%d: did not match pattern:\n  %s", base, lineNum, line)
				continue
			}

			requireNonEmpty(t, base, lineNum, g, "pri", "ts", "host", "app", "pid", "msg")

			if g["app"] != "pvedaemon" {
				continue
			}
			pveCount++

			msg := g["msg"]
			switch {
			case strings.Contains(msg, "UPID:"):
				requireNonEmpty(t, base, lineNum, g, "pve_action", "upid", "task_type", "task_user")
			case strings.Contains(msg, "successful auth") || strings.Contains(msg, "authentication failure"):
				requireNonEmpty(t, base, lineNum, g, "pve_user", "auth_result")
			case strings.HasPrefix(msg, "VM "):
				requireNonEmpty(t, base, lineNum, g, "qga_vmid", "vm_error")
			}
		}
	}

	t.Logf("matched %d syslog sample lines (%d pvedaemon)", totalLines, pveCount)
}

func TestUnifiCefMultiWordHost(t *testing.T) {
	type extraction struct {
		Name   string `toml:"name"`
		Params string `toml:"params"`
	}
	type extractorFile struct {
		Extraction []extraction `toml:"extraction"`
	}

	var cfg extractorFile
	path := filepath.Join("..", "..", "gravwell", "extractors", "unifi-cef.toml")
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	if len(cfg.Extraction) == 0 {
		t.Fatalf("expected at least one [[extraction]] block in %s", path)
	}

	re, err := regexp.Compile(cfg.Extraction[0].Params)
	if err != nil {
		t.Fatalf("compile unifi-cef regex: %v", err)
	}

	cases := []struct {
		name string
		line string
		want map[string]string
	}{
		{
			name: "security event with multi-word UNIFIhost",
			line: "Dec 28 18:14:19 Cloud-Gateway-Ultra CEF:0|Ubiquiti|UniFi Network|11.1.65|201|Threat Detected and Blocked|7|UNIFIcategory=Security UNIFIhost=Cloud Gateway Ultra proto=UDP spt=443 dpt=49511 act=blocked app=Other UNIFIrisk=medium UNIFIpolicyName=CINS Army Reputation List UNIFIpolicyType=IDS/IPS UNIFIdirection=incoming deviceInboundInterface=Internet 1 deviceOutboundInterface=Default UNIFIdeviceMac=02:00:00:00:00:01 UNIFIdeviceName=Cloud Gateway Ultra UNIFIdeviceModel=UCG-Ultra UNIFIdeviceIp=192.0.2.1 UNIFIdeviceVersion=6.0.19 src=203.0.113.1 UNIFIsrcZone=External UNIFIsrcRegion=US UNIFIdstClientAlias=host-5 UNIFIdstClientHostname=host-4 UNIFIdstClientMac=02:00:00:00:00:02 UNIFIdstClientModel=Apple host-4 15 Pro Max UNIFIdstZone=Internal UNIFItotalBytes=2569 UNIFItotalPackets=3 UNIFIpacketsReceived=1 UNIFIpacketsSent=2 UNIFIbytesReceived=85 UNIFIbytesSent=2484 UNIFIflowCount=1 UNIFIflowId=null UNIFIflowStartTime=Dec 28, 2026 at 6:11:34.769 PM UNIFIipsSessionId=1898900533453587 UNIFIipsSignature=ET CINS Active Threat Intelligence Poor Reputation IP group 183 UNIFIipsSignatureId=2403482 UNIFIutcTime=2026-12-29T01:14:19.906Z msg=A network intrusion attempt from 203.0.113.1 to host-5 has been detected and blocked.",
			want: map[string]string{
				"unifi_host":  "Cloud Gateway Ultra",
				"category":    "Security",
				"action":      "blocked",
				"policy_name": "CINS Army Reputation List",
				"src_ip":      "203.0.113.1",
				"dst_port":    "49511",
				"dst_client":  "host-5",
			},
		},
		{
			name: "wifi client event with multi-word UNIFIhost",
			line: "Dec 28 18:20:00 Cloud-Gateway-Ultra CEF:0|Ubiquiti|UniFi Network|11.1.65|400|WiFi Client Connected|2|UNIFIcategory=Client Devices UNIFIhost=Cloud Gateway Ultra UNIFIconnectedToDeviceName=Office AP UNIFIconnectedToDeviceIp=192.0.2.10 UNIFIconnectedToDeviceMac=02:00:00:00:00:0a UNIFIconnectedToDeviceModel=U6-Pro UNIFIconnectedToDeviceVersion=6.6.77 UNIFIclientAlias=host-5 UNIFIclientHostname=host-4 UNIFIclientIp=192.0.2.50 UNIFIclientMac=02:00:00:00:00:02 UNIFIwifiChannel=36 UNIFIwifiChannelWidth=80 UNIFIwifiName=LabWiFi UNIFIwifiBand=5GHz UNIFIWiFiRssi=-58 UNIFInetworkName=Default UNIFInetworkSubnet=192.0.2.0/24 UNIFInetworkVlan=1 UNIFIutcTime=2026-12-29T01:20:00.000Z msg=host-5 connected to LabWiFi.",
			want: map[string]string{
				"unifi_host":   "Cloud Gateway Ultra",
				"category":     "Client Devices",
				"client_alias": "host-5",
				"client_ip":    "192.0.2.50",
				"ssid":         "LabWiFi",
			},
		},
	}

	names := re.SubexpNames()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			match := re.FindStringSubmatch(tc.line)
			if match == nil {
				t.Fatalf("regex did not match line: %s", tc.line)
			}
			got := make(map[string]string, len(names))
			for i, name := range names {
				if name != "" {
					got[name] = match[i]
				}
			}
			for k, wantVal := range tc.want {
				if got[k] != wantVal {
					t.Errorf("field %q = %q, want %q", k, got[k], wantVal)
				}
			}
		})
	}
}
