> **Rebuilding my home lab from bare metal, with backups first this time**

> I recently reformatted the wrong drive and lost my Proxmox host. So there went my configs and the first few weeks of a project and my home lab. This week I rebuilt it scratch, and the first thing I  did was learn from my mistake and started with backups.

> **What I'm building**

> Over the next ten weeks I’ll rebuild it on a Dell PowerEdge R730. I’ll have  Gravwell ingesting logs from my local environment, regex extractors with Go tests, a custom Go ingester, and a private AI assistant running on a Tesla P100. Everything goes in a public repo: [gravwell-homelab](https://github.com/HH-Gravlab/gravwell-homelab).

> **A disk layout that survives mistakes and dead drives**

> The R730's seven drives used to be in RAID 0 which gave me maximum space but no redundancy. I also had the speeds somehow backwards. I'd treated the 12 Gb/s pair as my fast pool, and the 6 Gb/s link as the slow. Rotation speed is what matters, so the 15k RPM drives are the quick ones. So I redid my storages with some new, to me at least, drives.

> The new layout:

> * `pve-mirror`, two 600 GB drives in RAID 1: Proxmox and my containers  
> * `vmdata`, three 600 GB 15k drives in RAID 5: the Gravwell VM  
> * `backup`, a 1.2 TB drive on its own, so backups never share disks with what they protect  
> * `scratch`, a 900 GB drive: throwaway VMs for break-fix experiments

> Now one drive can fail without taking Proxmox, the containers or Gravwell with it. I won't be restarting the project again for the same mistake. And the install target is the only \~600 GB disk, easy to spot on the installer screen, which is exactly where things went wrong last time.

> **Backups from day one**

> * Every guest is backed up weekly, keeping the last four.  
> * Guest backups don't include the host's own settings, so a weekly job archives `/etc/pve`, the network config and the driver setup.  
> * The backup disk still lives on the same server, so once a month the newest archives get copied off it.

> **My pre-install checklist now**

> 1. Write down every disk's slot and size before touching the controller.  
> 2. Unplug every USB drive except the installer.  
> 3. On the installer's summary page, match the target disk's size to my notes.  
> 4. Know where the latest backup is before clicking Install.

> The rebuild notes are in `docs/rebuild.md` in the repo: [rebuild.md](https://github.com/HH-Gravlab/gravwell-homelab/blob/main/docs/rebuild.md).

> **Next week:** NVIDIA's driver for a Pascal card on Proxmox's new kernel, and getting the P100 into a container.

