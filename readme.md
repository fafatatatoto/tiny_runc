# tiny_runc

A tiny Linux container runtime built from scratch in Go — namespaces, cgroups, `pivot_root`, and veth networking.

Goal: learning how containers actually work under the hood.

## Features

- **Namespaces**: UTS, PID, Mount, Network
- **Filesystem**: bind-mount + `pivot_root`, with `/proc` and `/dev/pts`
- **Cgroups**: `pids.max`, `memory.nax`, `cpu.max` limit
- **Network**: bridge + veth pair + NAT for outbound internet
- **Security**: drop selected capabilities before `exec`

## Requirements

- Linux (real machine or VM recommended; WSL2 may differ for NAT)
- Go 1.22+ 
- Root privileges (for network setup and cgroups)
- A root filesystem at `./rootfs` (e.g. from `debootstrap`)
- `iptables` (for MASQUERADE / outbound access)
- Optional inside rootfs: `iproute2`, `iputils-ping` for easier debugging

## Quick start

```bash
# 1. Prepare a minimal rootfs (example: Debian)
sudo debootstrap --variant=minbase stable ./rootfs http://deb.debian.org/debian

# 2. Build
go build -o tiny_runc .

# 3. Run a shell inside the container
sudo ./tiny_runc run /bin/bash
```

Inside the container:

```bash
hostname          # should be "container"
ps aux            # PIDs start from 1 in this namespace
ping -c 2 10.200.0.1   # bridge gateway
ping -c 2 1.1.1.1      # outbound (needs NAT + ip_forward)
```

If `ip` / `ping` are missing in the rootfs, install them with `chroot` on the host, or inspect the netns from the host:

```bash
# On the host, while the container is still running:
sudo nsenter --net=/proc/<PID>/ns/net ip addr
sudo nsenter --net=/proc/<PID>/ns/net ip route
```

## Usage

```text
sudo ./tiny_runc run <cmd> [args...]
```

Examples:

```bash
sudo ./tiny_runc run /bin/bash
```

## How it works

### control flow (`run` → `child` re-exec)

```text
┌──────────── parent (run) ────────────┐
│  clone UTS/PID/MNT/NET namespaces    │
│  start child via /proc/self/exe      │
│  create bridge + veth                │
│  move veth peer into child netns     │
│  signal child over a pipe            │
│  wait                                │
└─────────────────┬────────────────────┘
                  │ pipe (veth name)
                  ▼
┌──────────── child ───────────────────┐
│  configure eth0 + default route      │
│  apply cgroup pids limit             │
│  set hostname                        │
│  pivot_root into ./rootfs            │
│  mount proc / devpts, write DNS      │
│  drop capabilities                   │
│  exec user command                   │
└──────────────────────────────────────┘
```

The parent can't finish host-side networking after a blocking `Run()`, so it uses `Start()` with a pipe so the child waits until the veth has been moved into its network namespace.

### Namespaces

| Flag | Role |
|------|------|
| `CLONE_NEWUTS` | Own hostname (`container`) |
| `CLONE_NEWPID` | Isolated PID tree (init is PID 1) |
| `CLONE_NEWNS` | Own mount tree for `pivot_root` |
| `CLONE_NEWNET` | Own network stack (lo, eth0, routes) |

### Filesystem isolation

The runtime bind-mounts `./rootfs`, then calls `pivot_root` so the process root becomes that tree and the old host root is detached. That is stronger than `chroot` alone: mounts and `/proc` are set up inside the new root so tools see a container-shaped view of the system.

### Cgroups

The child joins `/sys/fs/cgroup/container_fs` and sets `pids.max` (currently `20`) so fork bombs inside the container are limited.

### Networking

Default topology:

```text
[container eth0 10.200.0.2/24]
        │
     veth pair
        │
[host veth] ── [bridge0 10.200.0.1/24] ── NAT (MASQUERADE) ── internet
```

Constants live in `internal/network/config.go`:

- Bridge: `10.200.0.1/24`
- Container: `10.200.0.2/24`
- Gateway: `10.200.0.1`
- DNS: written to `/etc/resolv.conf` as `8.8.8.8` after `pivot_root`

### Capabilities

Before `exec`, the runtime drops `CAP_SYS_ADMIN` and `CAP_SYS_MODULE` from the bounding set so the container process keeps fewer dangerous privileges than a full host root shell.

## Project layout

```text
.
├── main.go                 # CLI entry (run / child)
├── rootfs/                 # container root filesystem (not always in git)
└── internal/
    ├── container/          # lifecycle: Run / Child orchestration
    ├── namespace/           # clone flags, hostname
    ├── filesystem/         # pivot_root
    ├── cgroup/             # resources limit
    ├── network/            # bridge, veth, NAT, child eth0
    ├── security/           # capability dropping
    └── util/               # shared helpers
```

## Achieved

### Namespaces & process
- Hostname is `container` (UTS)
- First process appears as PID 1 inside the container (PID)
- Host processes are not listed by container `ps` (PID)

### Filesystem
- Process root is `./rootfs` after `pivot_root` (host paths like `/home` are not visible)
- `/proc` and `/dev/pts` are mounted inside the container
- `/etc/resolv.conf` is set to `nameserver 8.8.8.8`

### Networking
- Host `bridge0` is up with `10.200.0.1/24`
- Container `eth0` has `10.200.0.2/24`
- Default route is via `10.200.0.1`
- `ping 10.200.0.1` succeeds
- `ping 1.1.1.1` succeeds when `ip_forward` + iptables MASQUERADE work
- DNS works (`ping` / `curl` a hostname) when resolv.conf + outbound NAT are OK

### Cgroups & security
- Process is placed under `/sys/fs/cgroup/container_fs` with `pids.max=20, memory.max=100MB, cpu.max=20%` 
- Creating more than the pid limit fails, allocating over 100MB triggers an Out of Memory (OOM) kill, and CPU-intensive workloads are limited to 20% of one CPU
- `CAP_SYS_ADMIN` and `CAP_SYS_MODULE` are dropped from the bounding set before `exec`

### Runtime mechanics
- Parent/child re-exec via `/proc/self/exe` with pipe sync for veth

## Limitations

- Single fixed container IP; no multi-container allocator yet
- No image pull / OCI unpack; need to bring your own `rootfs`
- Requires root (user namespace / rootless not enabled)

## Roadmap

1. rootless mode
2. Overlay filesystem
3. Multi-container IP allocation
4. Optional OCI image unpack support

## References

- [Liz Rice — Containers From Scratch](https://www.youtube.com/watch?v=8fi7uSYlOdc)
- [OCI Runtime Spec](https://github.com/opencontainers/runtime-spec)
- [runc](https://github.com/opencontainers/runc)
- `man 7 namespaces`, `man 7 cgroups`, `man 2 pivot_root`, `man 2 `

## License


