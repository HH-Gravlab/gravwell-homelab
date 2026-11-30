# **Host rebuild: Dell PowerEdge R730**

Rebuilt from bare metal in November 2026 after the previous install was lost to a reformatting error. Below is the disk layout, storage, and backup setup so the host can be rebuilt again if needed.

## **Hardware**

| Slot | Size | Speed | Interface | Used in |
| ----- | ----- | ----- | ----- | ----- |
| 0 | 900 GB | 10k RPM | 6 Gb/s SAS | `scratch` |
| 1 | 600 GB | 10k RPM | 12 Gb/s SAS | `pve-mirror` |
| 2 | 600 GB | 10k RPM | 12 Gb/s SAS | `pve-mirror` |
| 3 | 600 GB | 15k RPM | 6 Gb/s SAS | `vmdata` |
| 4 | 600 GB | 15k RPM | 6 Gb/s SAS | `vmdata` |
| 5 | 600 GB | 15k RPM | 6 Gb/s SAS | `vmdata` |
| 6 | 1.2 TB | 10k RPM | 6 Gb/s SAS | `backup` |

Not installed: some 300 GB 15k drives as well as some 7k drives, kept as spares.

Lesson learned: That when you add disks to raid or that need formatting TRIPLE CHECK what you're running. With spinning disks the interface doesn't matter, because one drive can't fill either link. However rotation speed does, so the 15k drives are much more beneficial.

## **RAID layout (PERC, created in this order)**

| VD | Name | RAID | Slots | Usable | Write policy |
| ----- | ----- | ----- | ----- | ----- | ----- |
| 0 | `pve-mirror` | RAID 1 | 1-2 | 558 GB | Write Back |
| 1 | `vmdata` | RAID 5 | 3-5 | 1.1 T | Write Back |
| 2 | `backup` | RAID 0 (single disk) | 6 | 1.1 T | Write Back |
| 3 | `scratch` | RAID 0 (single disk) | 0 | 884 GB | Write Back |

Any one drive in `pve-mirror` or `vmdata` can fail without data loss. `backup` and `scratch` have no redundancy on purpose: losing `backup` costs only old backups, and `scratch` holds nothing that matters.

Previous layout, for comparison: one RAID 0 pool, which meant maximum space and no redundancy.

## **Proxmox**

| Setting | Value |
| ----- | ----- |
| Version | Proxmox VE 9.2.41 |
| Kernel | 7.0.14-30-pve, pinned |
| Install target | VD0 `pve-mirror`, ext4 |
| Repositories | Enterprise disabled; No-Subscription enabled |
| Time zone | America/Boise |

## **Storage**

| Proxmox storage | Type | On | Content | Holds |
| ----- | ----- | ----- | ----- | ----- |
| `local` | Directory | VD0 | ISOs, templates | Installer ISOs, container templates |
| `local-lvm` | LVM-thin | VD0 | Container and VM disks | AI container 210, dev container 230 |
| `vmdata` | LVM-thin | VD1 | VM disks | Gravwell VM |
| `backup` | Directory (ext4) | VD2 | VZDump backups | Weekly backups, host config archives |
| `scratch` | Directory (ext4) | VD3 | Disk images, ISOs | Throwaway test VMs |

## **Backups**

| What | How | Schedule | Kept |
| ----- | ----- | ----- | ----- |
| Every VM and container | Proxmox backup job, snapshot mode, to `backup` | Sundays 02:00 | Last 4 |
| Host settings (`/etc/pve`, network, modprobe, systemd units, rsyslog) | `/etc/cron.weekly/host-config-backup` | Weekly | Last 8 |
| Off-server copy | `scp` newest archives to my computer or a USB drive | Monthly | Latest |

## **Pre-install checklist**

Run through this before any OS install or RAID change:

1. Write down every disk's slot, size and model before touching the controller.  
2. Unplug every USB drive except the installer.  
3. On the installer's summary page, match the target disk's size to these notes. `pve-mirror` is the only \~600 GB volume.  
4. Know where the latest backup is, and that it's newer than your last important change.

## **Verification**

Output captured after the rebuild (IPs, hostnames and serial numbers removed):

```
$ pveversion
9.2.41/2744df62e95c90e2

$ pvesm status
Name             Type     Status     Total (KiB)      Used (KiB) Available (KiB)        %
backup            dir     active      1152006848            2144      1093412296    0.00%
local             dir     active        98497780         5670268        87777964    5.76%
local-lvm     lvmthin     active       449445888               0       449445888    0.00%
scratch           dir     active       863529732            2104       819589072    0.00%
vmdata        lvmthin     active      1135738880               0      1135738880    0.00%
```

## **What I'd do differently next time**

* Configure my RAID controller and hard drives BEFORE working in my lab environment and not a few weeks in.  
* Configure backups even for the small steps.  Those steps added up to a lot more than anticipated when I made a mistake and had to rebuild.  

