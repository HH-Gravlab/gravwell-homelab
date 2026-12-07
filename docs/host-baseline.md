# Host baseline

Captured: 2026-12-02

## Proxmox version
```text
proxmox-ve: 9.3.0 (running kernel: 7.0.14-31-pve)
pve-manager: 9.3.1 (running version: 9.3.1/4cbab754a7da645d)
proxmox-kernel-helper: 9.2.2
proxmox-kernel-7.0: 7.0.14-31
proxmox-kernel-7.0.14-31-pve-signed: 7.0.14-31
```

## Kernel
```text
7.0.14-31-pve
```

## Storage
```text
Name             Type     Status     Total (KiB)      Used (KiB) Available (KiB)        %
backup            dir     active      1152006848            2144      1093412296    0.00%
local             dir     active        98497780         9297632        84150600    9.44%
local-lvm     lvmthin     active       449445888               0       449445888    0.00%
scratch           dir     active       863529732            2104       819589072    0.00%
vmdata        lvmthin     active      1135738880               0      1135738880    0.00%
```

## NVIDIA driver and GPU
```text
Wed Dec  2 16:22:16 2026       
+-----------------------------------------------------------------------------------------+
| NVIDIA-SMI 580.178.04             Driver Version: 580.178.04     CUDA Version: 13.0     |
+-----------------------------------------+------------------------+----------------------+
| GPU  Name                 Persistence-M | Bus-Id          Disp.A | Volatile Uncorr. ECC |
| Fan  Temp   Perf          Pwr:Usage/Cap |           Memory-Usage | GPU-Util  Compute M. |
|                                         |                        |               MIG M. |
|=========================================+========================+======================|
|   0  Tesla P100-PCIE-16GB           Off |   00000000:03:00.0 Off |                    0 |
| N/A   32C    P0             27W /  250W |       0MiB /  16384MiB |      0%      Default |
|                                         |                        |                  N/A |
+-----------------------------------------+------------------------+----------------------+

+-----------------------------------------------------------------------------------------+
| Processes:                                                                              |
|  GPU   GI   CI              PID   Type   Process name                        GPU Memory |
|        ID   ID                                                               Usage      |
|=========================================================================================|
|  No running processes found                                                             |
+-----------------------------------------------------------------------------------------+
```
