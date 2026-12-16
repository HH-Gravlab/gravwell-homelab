# An old GPU and a new project: using an old Tesla P100 in a current Proxmox container

Last week I rebuilt my lab. This week I got the GPU working again.

## Versions first

The card is an NVIDIA Tesla P100 with 16 GB of HBM2. It's an older Pascal (compute capability 6.0), and that decides almost everything... But it was what I could afford so its amazing. Nvidia has moved on though and the 580 drivers are the last ones supporting Pascal. The packaged 550 driver wont even build. What worked was the 580.178.04 installer with -m=kernal, which builds the module I need, and --dkms, so I don't have to rebuild it with future kernels. So I've pinned the kernel and AI tools to versions I've tested.

## Container or VM?

A VM with PCIe passthrough gives the card to the VM and uses the VM's driver. A container shares the host driver and gets the files passed in. I chose the container.  No IOMMU changes, no vfio changes, and the GPU remains shareable. I do lose isolation and that is a trade off. The full comparison is in docs/decisions/001-lxc-vs-vm-gpu.md

## What it took

1.  Kernel headers, some build tools and a nouveau blacklist on the host.
2.  The correct driver with -m=kernel --dkms.
3.  A boot service that creates /dev/nvidia-uvm. It isn't there by default, and without it CUDA apps fall back to the CPU.
4.  Four device files passed into an unprivileged container with Proxmox devN entries.
5.  Only the userspace half of the exact same driver version inside the container (--no-kernel-module).


![nvidia-smi capture](image.png)


The step that cost me the most time was trouble shooting my variable errors. I had set my version using $ver it was working great until I reset everything and came back a different day. The fix was closer inspection of the command execution. After noticing that and resetting the variable I just needed to run the commands again.


Next week: Ollama and Open WebUI, testing whether feeding the model Gravwell's docs offers improvement and building the questions to find out.
