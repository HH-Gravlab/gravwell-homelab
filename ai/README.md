# AI Stack & Hybrid Boundary


## Hardware & Pinned Versions
- **GPU:** NVIDIA Tesla P100 PCIe 16 GB (Pascal, compute capability 6.0) in unprivileged LXC `210`
- **Host Driver:** `580.178.04` (`-m=kernel --dkms`)
- **Ollama:** `0.40.21` (pinned)
- **Open WebUI:** `0.14.0` (pinned)
- **Local Models:** `qwen3:14b` (`22.58` tokens/s), `qwen2.5-coder:14b` (`23.72` tokens/s), `nomic-embed-text`
- **Cloud Model:** Gemini 4 Neon (`gemini-4-neon`) via Gemini web app and OpenAI-compatible API (`https://generativelanguage.googleapis.com/v1beta/openai/`)


## Data Boundary Rule
- **Local P100 only:** Raw, unscrubbed home logs (real IPs, MACs, device names), Gravwell Logbot (C10), and raw incident triage.
- **Gemini 4 Neon only:** Scrubbed samples (`logscrub`), `.example` configs, public Gravwell docs, Go tooling, and `rxdraft` cloud runs.


## Evaluations
- `rag-eval/gravwell-model-evaluation.md` — 12-question / 24-point Gravwell benchmark (local bare vs. local RAG vs. Neon vs. Opus 5.5)

