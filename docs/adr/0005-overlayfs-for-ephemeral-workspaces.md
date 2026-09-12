# ADR 0005: OverlayFS for Ephemeral Workspaces

- **Status**: Accepted
- **Date**: 2026-09-12
- **Deciders**: Silo Maintainers

## Context & Problem Statement

When AI coding agents run in a project repository, they may create scratch files, install arbitrary packages, or modify source code destructively. Users need the ability to run agent tasks safely:
1. Keeping the host source directory read-only or cleanly layered.
2. Providing a disposable copy-on-write scratch layer that can be inspected, merged, or instantly discarded.

## Decision Drivers

- **Zero Copy Overhead**: Creating a workspace for a 10GB repository should not duplicate 10GB of files.
- **Rollback Safety**: Instant teardown and cleanup without residual debris left in the host project tree.
- **Performance**: Native filesystem read/write throughput without user-space FUSE overhead.

## Considered Options

1. **Linux OverlayFS (Kernel Copy-on-Write)**: Native kernel overlay combining a read-only `lowerdir` (host repository) with a temporary `upperdir` and `workdir`.
2. **Full Directory Copy (`cp -a`)**: Simple but high disk usage and slow startup on large codebases.
3. **FUSE-based Filesystems (e.g., Overlayfs-FUSE)**: User-space overhead, slower compilation and file I/O.
4. **Git Worktrees**: Works only for Git repositories; does not isolate non-git temporary files, `/tmp`, or installed system packages.

## Decision Outcome

**Chosen option**: **Linux OverlayFS (Kernel Copy-on-Write)**.

Silo uses OverlayFS to mount workspace root filesystems. The project source is mounted read-only as `lowerdir`, with an isolated ephemeral directory as `upperdir`. All agent writes, package installations, and file modifications land in `upperdir`, allowing instant rollback or programmatic merge upon task completion.

## Consequences

### Positive
- Near-instant environment provisioning regardless of project size.
- Host files remain pristine unless changes are explicitly committed.
- Trivial environment destruction by removing the ephemeral `upperdir`.

### Negative
- Unprivileged user namespace OverlayFS mounts require Linux kernel >= 5.11 (standard in Ubuntu 22.04+, Debian 12+, Fedora 34+).

