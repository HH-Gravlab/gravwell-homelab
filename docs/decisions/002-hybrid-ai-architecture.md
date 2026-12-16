# 002. Hybrid AI Architecture (Local P100 + Gemini 4 Neon)


**Date:** 2026-12-16
**Status:** Accepted


## Context
I deployed Ollama and Open WebUI on an unprivileged Proxmox LXC container backed by a 16 GB Tesla P100 running `qwen3:14b`, `qwen2.5-coder:14b`, and `nomic-embed-text` over Gravwell's public documentation. To verify whether the local assistant was reliable enough to support Phases C and D, I built a 12-question, 24-point benchmark (`ai/rag-eval/gravwell-model-evaluation.md`) covering fact lookups, config/query authoring, troubleshooting, a fake-module trap (`geofence`), and a `grep -v` control.


## Measured Results
| Model | Run Type | Score (/24) | Hallucination Flags | Notable Outcome |
| --- | --- | :---: | :---: | --- |
| `qwen3:14b` (bare) | 3-run avg | 5.33 | 7.0 / run (21 total) | Failed all query authoring (Q7 = 0) and fell for `geofence` 3/3 times |
| `qwen3:14b` + RAG (`gravwell-helper`) | Single run* | 9.00 | 1 | Crushed hallucinations and aced `geofence` (2/2), but missed Q1 (`admin/changeme`) and scored 0 on Q7 |
| Gemini 4 Neon | Single run | 23 | — | Frontier accuracy across syntax, configs, and troubleshooting |
| Claude Opus 5.5 | Single run | 24 | — | Full accuracy across all 12 questions |


*\*Stopped after one full local RAG pass because the retrieval and query-authoring gaps were already clear.*


## Decision
Adopt a **two-tier hybrid AI workflow** enforced by a strict data boundary:
1. **Private / Local Tier (Tesla P100 — `qwen3:14b` & `qwen2.5-coder:14b`):** Handles raw, unscrubbed home logs (real IPs, MACs, device names), serves as Gravwell's zero-egress Logbot backend (Phase C10), and acts as the local baseline in `rxdraft` (Phase D5).
2. **Frontier / Cloud Tier (Gemini 4 Neon):** Handles Gravwell query/alert design, dashboard planning, RE2 regex drafting, Go code, and `rxdraft` cloud benchmarking—strictly on scrubbed samples (`logscrub`) and `.example` configs.


## Consequences
- **Positive:** Eliminates weeks of low-return local RAG tuning on 2016 hardware, accelerates SIEM dashboard/alert/Go delivery, and mirrors real enterprise SIEM data-handling policies.
- **Trade-off:** Requires enforcing `logscrub` before any log sample leaves the LAN, and introduces minimal paid API usage in Week 9 for `rxdraft` (`gemini-4-neon` via OpenAI-compatible API).
