# Architecture Decision Records (ADRs)

This directory contains the Architecture Decision Records (ADRs) for **Silo**. ADRs document significant architectural decisions made during the project's design and evolution, including the context, considered options, decision outcomes, and consequences.

## Format

ADRs in this project follow the standard MADR (Markdown Architectural Decision Records) format:
- **Title**: `NNNN-short-descriptive-title.md`
- **Status**: Proposed, Accepted, Deprecated, Superseded
- **Context & Problem Statement**
- **Decision Drivers**
- **Considered Options**
- **Decision Outcome & Rationale**
- **Consequences (Positive & Negative)**

## Index of Decisions

| ADR | Title | Status | Date |
| --- | ----- | ------ | ---- |
| [0001](0001-record-architecture-decisions.md) | Record Architecture Decisions | Accepted | 2026-09-12 |
| [0002](0002-single-binary-cli-first-architecture.md) | Single-Binary CLI-First Architecture | Accepted | 2026-09-12 |
| [0003](0003-bubblewrap-and-linux-namespaces-for-isolation.md) | Bubblewrap and Linux Namespaces for Isolation | Accepted | 2026-09-12 |
| [0004](0004-cgroups-v2-for-resource-control.md) | Cgroups v2 for Resource Quota Control | Accepted | 2026-09-12 |
| [0005](0005-overlayfs-for-ephemeral-workspaces.md) | OverlayFS for Ephemeral Workspaces | Accepted | 2026-09-12 |
| [0006](0006-sqlite-for-local-state-storage.md) | Embedded SQLite for Local State Storage | Accepted | 2026-09-12 |
| [0007](0007-declarative-yaml-agent-templates.md) | Declarative YAML Schema for Agent Templates | Accepted | 2026-09-12 |

