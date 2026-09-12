# Contributing to Silo

Thank you for your interest in contributing to **Silo**! Silo is a lightweight, single-binary sandbox and isolation tool designed specifically for running AI coding agents safely on Linux.

We welcome contributions of all kinds: bug fixes, new features, documentation improvements, security enhancements, and agent templates.

---

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
  - [Prerequisites](#prerequisites)
  - [Local Development Setup](#local-development-setup)
- [Finding Something to Work On](#finding-something-to-work-on)
  - ["Good First Issue" Labels](#good-first-issue-labels)
  - [Other Issue Labels](#other-issue-labels)
  - [Claiming an Issue](#claiming-an-issue)
- [Development Workflow](#development-workflow)
  - [Branching Strategy](#branching-strategy)
  - [Conventional Commits](#conventional-commits)
  - [Pre-PR Checklist](#pre-pr-checklist)
  - [Submitting a Pull Request](#submitting-a-pull-request)
- [Code Style & Guidelines](#code-style--guidelines)
  - [Go Code Conventions](#go-code-conventions)
  - [Testing Standards](#testing-standards)
  - [Agent Templates](#agent-templates)
- [Reporting Issues](#reporting-issues)
  - [Bug Reports](#bug-reports)
  - [Feature Requests](#feature-requests)
  - [Security Vulnerabilities](#security-vulnerabilities)

---

## Code of Conduct

All contributors and maintainers are expected to adhere to our [Code of Conduct](CODE_OF_CONDUCT.md). Please read it to understand our community standards and expectations.

---

## Getting Started

### Prerequisites

To build and test Silo locally, ensure you have the following installed:

- **Linux** (kernel 5.15+ recommended for full cgroups v2, user namespace, and OverlayFS support)
- **Go** (version 1.22 or newer) — [golang.org/dl](https://golang.org/dl/)
- **Task** (task runner) — [taskfile.dev](https://taskfile.dev/installation/)
- **Bubblewrap (`bwrap`)** (optional for basic builds, required for isolation runtime execution) — installed via your system package manager (e.g., `sudo apt install bubblewrap` or `sudo dnf install bubblewrap`)
- **golangci-lint** (recommended for local linting) — [golangci-lint.run](https://golangci-lint.run/)

### Local Development Setup

1. **Fork and clone the repository:**
   ```bash
   git clone https://github.com/<your-username>/Silo.git
   cd Silo
   ```

2. **Verify dependencies and environment:**
   ```bash
   task deps
   task tidy
   ```

3. **Build the CLI binary:**
   ```bash
   task build
   # Binary output will be in ./bin/silo
   ```

4. **Run unit tests:**
   ```bash
   task test
   ```

5. **Run linters and formatting checks:**
   ```bash
   task lint
   task fmt
   task vet
   ```

---

## Finding Something to Work On

### "Good First Issue" Labels

If you are new to the Silo codebase or open-source in general, look for issues marked with:

- `good first issue` — Well-scoped, beginner-friendly tasks that require minimal knowledge of Linux kernel internals or the complete codebase.
- `help wanted` — Tasks that the core team would love community help on, ranging from intermediate to advanced.

#### Examples of great first contributions:
- **Agent Templates (`templates/*.yaml`)**: Adding or refining YAML templates for emerging AI CLI tools (e.g., Claude Code, OpenAI Codex, Aider, Antigravity CLI).
- **CLI Flags & User Experience**: Adding convenience flags, improving human-readable table outputs, or enhancing error messages.
- **Shell Completions**: Adding or refining auto-completions for Bash, Zsh, or Fish.
- **Documentation & Guides**: Clarifying setup docs, fixing typos, adding usage examples, or writing architecture guides.
- **Unit Tests**: Increasing test coverage for CLI argument parsing, template validation, and SQLite store operations.

### Other Issue Labels

- `area/isolation` — Changes to namespaces, cgroups v2, seccomp, or network virtualization.
- `area/cli` — Cobra commands, output formatting, flags, and UX.
- `area/templates` — Agent startup configuration and template registry.
- `area/store` — SQLite persistence and environment metadata.
- `documentation` — Improvements to `docs/`, `README.md`, or code comments.
- `bug` — Confirmed defects requiring fixes.

### Claiming an Issue

To avoid duplicate effort:
1. Comment on the issue stating you would like to work on it (e.g., *"I'd like to work on this!"*).
2. Wait for a maintainer to assign the issue to you or give a thumbs-up.
3. If you get stuck or no longer have time, please leave a comment so someone else can pick it up.

---

## Development Workflow

### Branching Strategy

We follow a structured branching model:

- `main` — Production-ready, stable releases. Protected branch.
- `dev` — Integration branch for ongoing development. **Target your PRs against `dev`!**
- `feature/<name>` — New features or template additions.
- `fix/<name>` — Bug fixes.
- `docs/<name>` — Documentation updates.

### Conventional Commits

We encourage [Conventional Commits](https://www.conventionalcommits.org/) for clean git history and automated changelog generation:

```
<type>(<scope>): <short description>
```

**Common types:**
- `feat`: A new feature (e.g., `feat(cli): add --json flag to silo list`)
- `fix`: A bug fix (e.g., `fix(runtime): handle missing cgroup v2 controller gracefully`)
- `docs`: Documentation updates (e.g., `docs(templates): document environment variable overrides`)
- `test`: Adding or improving tests (e.g., `test(store): add unit tests for environment deletion`)
- `refactor`: Code changes that neither fix a bug nor add a feature
- `chore`: Build tasks, dependency updates, Taskfile changes

### Pre-PR Checklist

Before pushing your changes and opening a PR, ensure all checks pass locally:

```bash
# 1. Format code
task fmt

# 2. Check for lint issues
task lint

# 3. Run all unit tests
task test

# 4. Verify binary builds
task build
```

### Submitting a Pull Request

1. Push your branch to your fork:
   ```bash
   git push origin feature/my-feature-name
   ```
2. Open a Pull Request against the `dev` branch of `Al-Barbari/Silo`.
3. Fill out the PR description template:
   - What changed and why.
   - Related issue number (e.g., `Fixes #42` or `Closes #12`).
   - How you tested your changes.
4. Ensure all CI checks pass. If a check fails, inspect the log and push fixes to your branch.
5. Address reviewer feedback promptly.

---

## Code Style & Guidelines

### Go Code Conventions

- Write idiomatic Go adhering to [Effective Go](https://go.dev/doc/effective_go) and [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments).
- Keep dependencies minimal. Silo aims to remain a lean, self-contained single binary.
- Use structured error handling: wrap errors with context (`fmt.Errorf("creating workspace overlay: %w", err)`).
- Never ignore returned errors silently unless explicitly justified with a comment.

### Testing Standards

- **Unit tests**: Place unit tests next to the code under test (`*_test.go`).
- **Table-driven tests**: Prefer table-driven tests for validating multiple inputs, edge cases, and CLI flag variations.
- **Isolation/Security tests**: Tests in `tests/isolation/` test real Linux isolation boundaries. They may require root or `CAP_SYS_ADMIN` privileges. Use build tags or skip mechanisms if prerequisites are not met on non-Linux or unprivileged environments.

### Agent Templates

When creating or modifying agent YAML templates under `templates/`:
- Include accurate resource recommendations (CPU, memory, disk limits).
- Specify required runtime dependencies clearly.
- Test the template using `silo run <template>` before submitting.

---

## Reporting Issues

### Bug Reports

If you encounter a bug, please [open a GitHub Issue](https://github.com/Al-Barbari/Silo/issues) with:
- Clear title and summary.
- Steps to reproduce the issue.
- Expected behavior vs. actual behavior.
- System information: Linux distribution, kernel version (`uname -r`), Go version (`go version`), and `silo --version`.
- Log output or error messages (redacting any private tokens or paths).

### Feature Requests

Feature suggestions are welcome! Please open an issue or discussion topic describing:
- The problem you are trying to solve.
- Your proposed solution or CLI command syntax.
- Any alternative solutions or workarounds you considered.

### Security Vulnerabilities

⚠️ **Please do NOT report security vulnerabilities via public GitHub issues.**

Refer to our [Security Policy](SECURITY.md) for instructions on responsible, confidential disclosure.

---

Thank you for helping make Silo a safe, robust, and enjoyable tool for the open-source AI community!

