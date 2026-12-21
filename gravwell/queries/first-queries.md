# Starter Syslog Queries

Initial verification and host-health queries run against Proxmox and AI container syslog forwarded over TCP port `601` (`Keep-Priority=true`).

## 1. Verify ingestion with `logger` test message
```text
tag=syslog grep labtest
```

## 2. Verify RFC 5424 syslog field extraction (`Keep-Priority=true`)
```text
tag=syslog syslog Hostname Appname Message | table
```

## 3. Log volume by application (Host Health tile 1)
```text
tag=syslog syslog Appname | count by Appname | chart count by Appname
```

## 4. Failed SSH logins by host (Host Health tile 2)
```text
tag=syslog syslog Appname==sshd Hostname Message | grep -e Message "Failed" "Invalid" | count by Hostname | chart count by Hostname
```
