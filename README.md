# gravwell-homelab


A Proxmox home lab running Gravwell CE Advanced, a hybrid AI stack (Tesla P100 local Qwen + Gemini 4 Neon), SIEM dashboards and verified Gravwell Flows alerts, and Go tools that scrub, ingest, and test real network logs.


## Highlights
- **Dashboards & Verified Flows Alerts:** Host Health, Network & Firewall Overview, and Home-Lab Operations dashboards (`gravwell/dashboards/`, `gravwell/alerts/`)
- **Break-Fix Incident Write-Ups:** Four intentional Linux failures detected, fixed, alerted, and re-verified in Gravwell (`breakfix/`)
- **Custom Go Tooling:** `logscrub` privacy gate, `pve-ingester` for Proxmox API telemetry, and `rxdraft` RE2 benchmark CLI (`go/`)
- **Hybrid AI Benchmarks:** 24-point Gravwell docs evaluation (`ai/rag-eval/`) and Local Qwen vs. Cloud Neon regex scorecard (`ai/rxdraft-scorecard.md`)


## Progress
- [x] Host rebuilt on Proxmox VE 9.2 with RAID 1/5 + scheduled backups (`docs/rebuild.md`)
- [x] Tesla P100 GPU passed into unprivileged LXC container (`infra/proxmox/`, `docs/decisions/001-lxc-vs-vm-gpu.md`)
- [x] Local LLM + Gravwell RAG evaluation & pivot to Hybrid AI (`ai/rag-eval/`, `docs/decisions/002-hybrid-ai-architecture.md`)
- [x] Gravwell CE Advanced ingesting Proxmox syslog, UniFi CEF, and firewall logs (`gravwell/`)
- [ ] `logscrub`, RE2 auto-extractors with Go tests, CI, and Network dashboard (`go/extractors/`, `gravwell/extractors/`)
- [ ] Custom Go ingester (`pve-ingester`), Operations dashboard, and Flow Alert #1 (`go/cmd/pve-ingester/`)
- [ ] Break-fix scenarios with verified Gravwell Flows alerts (`breakfix/`, `gravwell/alerts/`)
- [ ] Hybrid `rxdraft` benchmark (Local Qwen vs. Gemini 4 Neon) (`go/cmd/rxdraft/`, `ai/rxdraft-scorecard.md`)
- [ ] Upstream `gravwell/wiki` contribution & `v0.1` release


## Measured Results
| Benchmark | Local `qwen3:14b` (Bare) | Local `qwen3:14b` + RAG | Gemini 4 Neon | Notes |
| --- | :---: | :---: | :---: | --- |
| 12-Question Gravwell Exam (/24) | 5.33 (3-run avg, 7.0 H/run) | 9.00 (1 run, 1 H) | 23 (1 run) | Opus 5.5 scored 24/24; P100 speed: [23.42] tok/s |
| `rxdraft` RE2 Benchmark (5 formats) | [TBD] | — | [TBD] | Populated in Week 9 (M8) |


## Repository Layout
- `docs/` — Architecture, bare-metal rebuild notes, UniFi setup, and architecture decision records
- `infra/` — Proxmox LXC GPU configs, boot service, systemd units, and rsyslog forwarding config
- `ai/` — Local/hybrid AI setup, system prompts, 24-point Gravwell eval, and `rxdraft` scorecard
- `gravwell/` — Storage wells, Simple Relay listeners, auto-extractors, queries, Flows alerts, and dashboards
- `go/` — `logscrub`, `pve-ingester`, `rxdraft`, and RE2 extractor unit tests
- `breakfix/` — Four Linux incident post-mortems with verified Gravwell Flows alerts
- `posts/` — Canonical long-form blog posts published via GitHub Pages


## Security Note
All license files, ingest secrets, API keys, internal IPs, MAC addresses, and personal device names are excluded via `.gitignore`, `gitleaks`, `.example` templates, and `logscrub`. Raw home logs never leave the local LAN.


## Posts
- Dec 1, 2026: [Rebuilding from bare metal, with backups first](posts/2026-12-01-rebuilding-from-bare-metal.md)
- Dec 8, 2026: [A 2016 GPU, a 2026 job: Tesla P100 in a Proxmox LXC](posts/2026-12-08-p100-in-a-container.md)
- Dec 17, 2026: [Grading my local LLM on 12 Gravwell questions—and pivoting to hybrid AI](posts/2026-12-17-local-llm-eval-and-hybrid-pivot.md)
