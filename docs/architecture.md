# Lab Architecture


## Overview
The lab runs on a single Dell PowerEdge R730 running Proxmox VE 9.2 with isolated storage pools (`pve-mirror` RAID 1 for OS/containers, `vmdata` 15k RAID 5 for Gravwell, `backup` single disk for scheduled snapshots + weekly host-config archives, and `scratch` for throwaway break-fix VMs).


## Data & AI Flow
1. **Log Sources:** Proxmox host + Linux VMs forward RFC 5424 syslog over TCP `601` (with local rsyslog queuing); UniFi Network forwards CEF activity events over UDP `5514` and firewall traffic logs over UDP `5515`; `pve-ingester` polls the Proxmox API with a read-only `PVEAuditor` token and ships JSON to `tag=pve`.
2. **SIEM Core (VM `220`, `gravwell`):** Gravwell CE Advanced (protected by `ufw`) stores logs in dedicated, size-capped wells (`syslog`, `network`, `pve`), parses fields via RE2 auto-extractors (`ax`), and powers three dashboards (Host Health, Network & Firewall, Home-Lab Operations) plus Gravwell Flows alerts.
3. **Private AI Tier (LXC `210`, `ai`):** Tesla P100 running Ollama (`qwen3:14b`, `qwen2.5-coder:14b`) and Open WebUI. Serves Gravwell's Logbot on-LAN so raw home logs never leave the network.
4. **Frontier AI Tier (Cloud — Gemini 4 Neon):** Receives only `logscrub`-anonymized samples and `.example` configs for query/alert engineering, RE2 drafting, Go tooling, and Week 9 `rxdraft` benchmarking.
