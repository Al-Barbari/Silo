# ADR 0003: Bubblewrap and Linux Namespaces for Isolation

- **Status**: Accepted
- **Date**: 2026-09-12
- **Deciders**: Silo Maintainers

## Context & Problem Statement

Running untrusted AI agents requires isolating processes, the filesystem, and system calls. Traditional approaches require root-privileged daemons (like Docker), heavyweight virtual machines (KVM/Firecracker), or pure unprivileged user namespaces which vary across Linux distributions.

## Decision Drivers

- **Rootless Security**: The sandbox should run without requiring persistent root privileges whenever possible.
- **Minimal Startup Latency**: Agent execution must start in <200ms without VM boot penalties.
- **Portability & Maintainability**: Wide compatibility across major Linux distributions (Ubuntu, Debian, Fedora, Arch).

## Considered Options

1. **Bubblewrap (`bwrap`) + Direct Linux Namespaces & Seccomp**: Battle-tested unprivileged container runner used by Flatpak and WebKitGTK sandbox.
2. **MicroVMs (Firecracker / Cloud-Hypervisor)**: Strongest hardware-assisted isolation, but requires KVM device access, guest kernels, and higher memory/startup overhead.
3. **OCI Container Daemons (Docker / containerd / Podman)**: Heavyweight daemon requirement, multi-layered dependencies, and slower cold-start times.

## Decision Outcome

**Chosen option**: **Bubblewrap (`bwrap`) backed by Linux namespaces (Mount, Net, PID, IPC, UTS, User) and Seccomp BPF filters**.

Bubblewrap provides an unprivileged, suid/user-namespace-safe wrapper around kernel namespace setup and bind mounts. Silo will orchestrate `bwrap` directly and apply custom seccomp profiles for syscall restriction.

## Consequences

### Positive
- Sub-200ms cold startup times with negligible memory overhead (~5MB).
- Runs in rootless mode without exposing high-privilege daemon attack surfaces.
- Simple integration without managing custom guest VM disk images or kernels.

### Negative
- Shares the host Linux kernel (unlike hardware MicroVMs). Relies on kernel isolation and seccomp filters to prevent kernel privilege escalation.
- Requires Bubblewrap installed or bundled on the host system.

