# 001: GPU access through an LXC container, not VM passthrough

Date: 2026-12-07
Status: Accepted

## Context
The P100 needs a local LLM (Ollama) for the AI assistant.
Proxmox offers two ways to give a guest a GPU: 
1. Share the host's driver with an LXC container 
2. Pass card to a VM with PCIe passthrough.

## Options
| | LXC sharing the host driver | VM with PCIe passthrough |
| --- | --- | --- |
| Host changes | Driver on the host only | IOMMU on, GPU bound to vfio-pci, host loses the card |
| Sharing | Several containers can use the GPU | One VM owns it |
| Guest driver | Userspace only, exact same version as the host | Full driver inside the VM |
| Isolation | Shared kernel | Separate kernel |
| Overhead | Lowest | VM RAM and CPU reserved |

## Decision
I used an unprivileged LXC container (210) sharing the host's NVIDIA 580.178.04 driver.

## Why
- One trusted workload, so a shared kernel is acceptable.
- No IOMMU or vfio changes, and nvidia-smi still works on the host.
- The GPU stays available to other containers later.

## Trade-offs
- The container's driver libraries must match the host exactly, so the
  driver and kernel are pinned.
- A host kernel update can break the GPU until DKMS rebuilds the module.

## What I'd revisit
Switch to VM passthrough if I ever need an untrusted workload on the GPU,
or a guest that needs its own kernel.  Perhaps add another P100 if I can get a good deal.  Or upgrade the entire thing.