# I graded my local LLM on 12 Gravwell questions—and changed my architecture

Last week I passed a 2016 Tesla P100 into a Proxmox container. This week I built a local RAG assistant on top of it (Ollama, Open WebUI, `qwen3:14b`, and Gravwell's public docs) and ran it through a 12-question, 24-point exam I wrote and verified against `docs.gravwell.io`.

## Why I built a real rubric

"It seems better" isn't an evaluation and random questions dont help me find what I need to change. My 12 questions mixed fact lookups (ingest ports, license tiers), writing real configs and queries (`syslog` listener, `sshd` chart), troubleshooting (hot-only ageout, packet-capture feedback loops), a trap question about a fake `geofence` module, and a `grep -v` control question to catch context pollution. Every fabricated flag or module also got a separate hallucination (`H`) flag.

## What the numbers showed

Bare `qwen3:14b` (averaged across 3 runs) scored **5.33 / 24** with **21 hallucination flags** (7 per run). It failed every Gravwell query and fell for the fake `geofence` module all three times.

Adding the system prompt and Gravwell docs cut hallucinations dramatically—down to **1**—and aced the `geofence` trap (`2/2`) without breaking the `grep -v` control.

Even so, the total score was only **9 / 24**. It missed Q1 (the default `admin/changeme` login) and still scored `0` on writing a Gravwell query. After one complete pass, it was obvious a 14B model on a P100 wouldn't carry daily engineering work, so I stopped after a single run instead of burning two more passes just to average a weak result.

For comparison, I ran the same 12 questions through two frontier cloud models: **Gemini 4 Neon scored 23/24** and **Claude Opus 5.5 scored 24/24**.

## Pivoting to a hybrid AI workflow

Rather than spend weeks tuning local RAG chunking, I'm keeping the P100 where local AI makes sense and moving heavy reasoning to the cloud:

- **Local P100 (`qwen3:14b` / `qwen2.5-coder:14b`):** Raw, unscrubbed home logs and on-LAN Gravwell Logbot testing where zero data leaves my network.
- **Cloud (Gemini 4 Neon):** Scrubbed configs, RE2 regex, Go tools, and SIEM dashboards/alerts—with a Go scrubber (`logscrub`) enforcing the boundary.

Full rubric, answer key, scores, and Decision Record 002 are in the repo: [gravwell-homelab](https://github.com/HH-Gravlab/gravwell-homelab/).

**Next week:** My Gravwell CE Advanced license is ready. Proxmox syslog starts flowing.
