# gravwell-homelab

A Proxmox home lab running Gravwell, a local LLM on a Tesla P100, and Go tools that ingest, parse and test real network logs.

## Progress
- [x] Host rebuilt, repo skeleton
- [ ] GPU in an LXC container
- [ ] Local assistant grounded in Gravwell docs
- [ ] Gravwell ingesting Proxmox and UniFi logs
- [ ] Regex extractors with Go tests
- [ ] Custom Go ingester
- [ ] Break-fix scenarios
- [ ] AI regex grader

## Security note
Secrets, license files, internal IPs, MAC addresses and personal device names are scrubbed before commit. Configs are committed as .example files.
