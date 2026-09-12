# ADR 0004: Cgroups v2 for Resource Quota Control

- **Status**: Accepted
- **Date**: 2026-09-12
- **Deciders**: Silo Maintainers

## Context & Problem Statement

Autonomous agents may generate runaway processes, recursive compiler invocations, fork bombs, or uncontrolled memory allocations. Without kernel-level resource constraints, a single agent session can starve the host system or crash other processes.

## Decision Drivers

- Need hard, non-bypassable limits on CPU, memory (including swap), and process count (`pids.max`).
- Modern Linux distributions (Ubuntu 22.04+, Debian 11+, Fedora 31+, RHEL 9+) standardize on cgroups v2 (unified hierarchy).
- Support dynamic quota adjustments (e.g. `silo quota set`).

## Considered Options

1. **Cgroups v2 (Unified Hierarchy)**: Modern standard, supported out-of-the-box on modern Linux distros, robust memory/swap accounting, unprivileged delegation support (`systemd --user` scopes).
2. **Cgroups v1 (Legacy Dual Hierarchy)**: Fragmented controllers, deprecated in modern systemd and kernels.
3. **POSIX Resource Limits (`ulimit`/`setrlimit`)**: Process-level only, bypassable across forks or subshells, no multi-core CPU percentage quotas.

## Decision Outcome

**Chosen option**: **Cgroups v2 (Unified Hierarchy)**.

Silo will interact directly with `/sys/fs/cgroup` and/or systemd user slice APIs to configure:
- `cpu.max` / `cpu.weight` for CPU quotas
- `memory.max` and `memory.swap.max` for strict memory caps
- `pids.max` to prevent fork bombs

## Consequences

### Positive
- Unified interface for all controllers.
- Accurate memory tracking including page cache and kernel allocations.
- Seamless integration with systemd user session slices.

### Negative
- Environments running on legacy Linux kernels (< 5.8) or with cgroup v1 enabled may require upgrading or enabling `systemd.unified_cgroup_hierarchy=1`.

