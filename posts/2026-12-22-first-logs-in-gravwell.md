# First logs in: Proxmox syslog into Gravwell CE Advanced

My Proxmox host and AI containers are talking to Gravwell now.  I also spent so much time last week running and rerunning everything through my exam that I caught a configuration bug before I even saw a log.

## Wells before data

I created three storage wells (`syslog`, `network`, and `pve`) on a dedicated 500 GB disk so each log stream is isolated.  I also added a `LinkedList` queue (`queue.size=”10000”`) on the rsyslog side so logs buffer locally if the indexer restarts.

## The catch

While I was configuring my Simple Relay listener over TCP 601 I remembered, from question six on last week's benchmark, that Gravwell’s `syslog` search module requires `Keep-Priority=true` on the listener.  Adding that upfront meant `tag=syslog syslog Hostname Appname Message | table` parsed cleanly.

![Systems & Health and starter Host Health dashboard tile](../docs/images/post4-host-health.png)

Scrubbed configs and starter queries are in `gravwell/` in the repo: [[link](https://github.com/HH-Gravlab/gravwell-homelab)]. Over Christmas week I'm wiring up UniFi CEF and firewall logs plus local Logbot.

