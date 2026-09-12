# ADR 0007: Declarative YAML Schema for Agent Templates

- **Status**: Accepted
- **Date**: 2026-09-12
- **Deciders**: Silo Maintainers

## Context & Problem Statement

Different AI agents require varying runtime environments, dependencies (e.g. Node.js for Claude Code, Python for Aider, Go/Rust binaries for others), resource requirements, egress allowlists, and startup flags. Users need a simple way to launch known agents without manually specifying dozens of CLI flags every time.

## Decision Drivers

- **Human Readability & Customizability**: Templates must be easy for developers to write, inspect, and share.
- **Validation**: Schema must be statically checkable to prevent invalid configurations.
- **Extensibility**: Support both built-in templates (shipped with Silo) and custom user templates (local files or URLs).

## Considered Options

1. **Declarative YAML Templates**: Standard format with human-readable keys for resources, filesystem mounts, network egress, and entrypoints.
2. **Custom Shell Scripts**: Maximum flexibility, but difficult to validate, parse resource limits from, or inspect safely.
3. **Containerfile / Dockerfile DSL**: Familiar, but carries container build semantics and lacks declarative agent-specific resource/egress boundaries.

## Decision Outcome

**Chosen option**: **Declarative YAML Templates**.

Silo defines a versioned YAML schema for agent templates located in `templates/` (and custom user paths). Templates define:
- Metadata (`name`, `version`, `description`)
- Resource defaults (`cpu_limit`, `memory_limit`, `pids_limit`)
- Network policy (`egress.allow`, `egress.block`)
- Filesystem settings (`writable_workspace`, `ephemeral`, `bind_mounts`)
- Entrypoint (`command`, `args`, `env`)

## Consequences

### Positive
- Intuitive and version-controllable.
- Enables single-command startup: `silo run claude-code`.
- Facilitates community template contributions under `templates/*.yaml`.

### Negative
- Template parser and validator must handle schema versions and backward compatibility.

