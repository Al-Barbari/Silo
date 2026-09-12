# ADR 0002: Single-Binary CLI-First Architecture

- **Status**: Accepted
- **Date**: 2026-09-12
- **Deciders**: Silo Maintainers

## Context & Problem Statement

Building an agent sandbox system could be approached either as a distributed client-server architecture (daemon + web API + CLI) or as a standalone CLI-first tool. Starting with a full client-server architecture introduces operational overhead, network security concerns, and broad attack surfaces before the fundamental isolation layer is tested and verified.

## Decision Drivers

- **Security Focus**: The Linux kernel isolation core must be bulletproof before building networked API endpoints.
- **Developer Ergonomics**: Users running local AI agents on VPS or development workstations need zero-setup, immediate execution without managing long-running daemons.
- **Portability**: Shipping a single statically linked binary simplifies distribution (`.deb`, `.rpm`, Homebrew, `curl | sh`).

## Considered Options

1. **Single Static Go Binary (CLI-First for v1)**: Single binary with embedded state; future v2 can expose daemon/API features without changing the core engine.
2. **Client-Server Daemon (Docker/Podman style)**: A central background daemon managing environments over a UNIX/TCP socket with a thin CLI client.
3. **Web API & UI from Day 1**: Full multi-tier application with Go backend, PostgreSQL, and SvelteKit frontend.

## Decision Outcome

**Chosen option**: **Single Static Go Binary (CLI-First for v1)**.

For v1.0, Silo is structured as a standalone CLI tool compiled from Go (`cmd/silo`). It directly orchestrates kernel namespaces, cgroups, and Bubblewrap per command execution. A Web API / UI layer (v2.0) will be layered cleanly on top of the established isolation engine in a future release.

## Consequences

### Positive
- Zero runtime background memory overhead when idle.
- Extremely simple installation and distribution (one static binary).
- Reduced attack surface: no exposed HTTP ports or root daemon sockets in v1.
- Allows rapid iteration on the core security guarantees.

### Negative
- Concurrent multi-user web dashboard capabilities are deferred to v2.

