# UniFi Logging to Gravwell

## Setup
- **UniFi menu path:** Settings > CyberSecure > Traffic Logging > Activity Logging (Syslog) > **SIEM Server** *(newer UniFi versions consolidate activity CEF and firewall syslog into a single SIEM Server destination rather than two separate menus)*.
- **Destination:** Gravwell VM (`10.0.10.20`), UDP port `5514` (`tag=unifi-cef`).
- **Categories enabled:** Monitoring, Security, System, Internet (with **Syslog Logging** enabled on selected firewall rules under Policy Engine).
- **NetFlow (IPFIX):** Left disabled—NetFlow requires Gravwell's binary NetFlow ingester rather than Simple Relay.

## Verification Queries
```text
tag=unifi-cef | limit 10
tag=unifi-cef cef Name UNIFIclientHostname UNIFIclientIp UNIFIclientMac | table
```
