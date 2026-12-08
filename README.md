# gravwell-homelab

A Proxmox home lab running Gravwell, a local LLM on a Tesla P100, and Go tools that ingest, parse and test real network logs.

## Progress
- [x] Host rebuilt, repo skeleton
- [X] GPU in an LXC container
- [ ] Local assistant grounded in Gravwell docs
- [ ] Gravwell ingesting Proxmox and UniFi logs
- [ ] Regex extractors with Go tests
- [ ] Custom Go ingester
- [ ] Break-fix scenarios
- [ ] AI regex grader

## Security note
Secrets, license files, internal IPs, MAC addresses and personal device names are scrubbed before commit. Configs are committed as .example files.

## Posts

| Date | Post | Covers |
| --- | --- | --- |
| 2026-12-01 | [Rebuilding my home lab from bare metal, with backups first this time](posts/2026-12-01-rebuilding-from-scratch.md) · [LinkedIn](https://lnkd.in/p/gaSq5V-q) | Phase 0: RAID layout, storage, backups |
| 2026-12-08 | [A 2016 GPU, a 2026 job: the Tesla P100 in a Proxmox container](posts/2026-12-08-p100-in-a-container.md) · [LinkedIn](https://lnkd.in/p/g3NqeUeh) | Phase A: NVIDIA 580 driver on kernel 7, GPU shared with an LXC container |

## Docs

- [Host rebuild notes](docs/rebuild.md): disk layout, storage, backup schedule, pre-install checklist
- [Host baseline](docs/host-baseline.md): Proxmox, kernel, storage and GPU versions
- [Decision 001: GPU through LXC, not VM passthrough](docs/decisions/001-lxc-vs-vm-gpu.md)

