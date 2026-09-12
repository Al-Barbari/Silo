# ADR 0006: Embedded SQLite for Local State Storage

- **Status**: Accepted
- **Date**: 2026-09-12
- **Deciders**: Silo Maintainers

## Context & Problem Statement

Silo needs to persist environment metadata (active environments, resource limits, PID mappings, creation timestamps, template references) and audit logs (commands executed, events, lifecycle transitions) across CLI invocations.

## Decision Drivers

- **Zero External Dependencies**: Must not require running a separate database daemon (PostgreSQL, MySQL, Redis).
- **ACID Transactions & Reliability**: Concurrent CLI invocations must not corrupt state.
- **Rich Querying**: Fast filtering for commands like `silo list`, `silo inspect`, and `silo logs`.

## Considered Options

1. **Embedded SQLite (via modern pure-Go or CGO driver)**: ACID-compliant, single-file storage, rich SQL querying.
2. **JSON / YAML files on disk (`~/.silo/environments/*.json`)**: Simple, but vulnerable to corruption during concurrent writes and requires manual locking.
3. **Embedded Key-Value Store (BoltDB / BadgerDB)**: Fast key-value operations, but lacks SQL query capabilities for audit log analysis and filtering.

## Decision Outcome

**Chosen option**: **Embedded SQLite**.

Silo stores local state in an embedded SQLite database at `~/.local/share/silo/silo.db` (or `/var/lib/silo/` when run as root). It tracks:
- Environment state (ID, name, status, config, cgroup path, netns path)
- Audit log events (timestamp, environment ID, command, exit code, message)

## Consequences

### Positive
- Single-file database with zero daemon management.
- Robust concurrent transaction support via WAL mode.
- Enables expressive queries for audit logs and environment inspection.

### Negative
- Schema migrations must be managed within the Go binary as new features are added.

