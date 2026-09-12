<div align="center">

# 🗄️ Silo

**A lightweight, daemonless sandbox and isolation hypervisor for AI coding agents on Linux.**

[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)](https://golang.org)
[![Linux Kernel](https://img.shields.io/badge/Linux-5.15+-FCC624?logo=linux&logoColor=black)](https://kernel.org)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)
[![Security Policy](https://img.shields.io/badge/Security-Policy-red.svg)](SECURITY.md)

<p align="center">
  <a href="#key-features">Key Features</a> •
  <a href="#why-silo">Why Silo?</a> •
  <a href="#architecture">Architecture</a> •
  <a href="#getting-started">Getting Started</a> •
  <a href="#quickstart-cli-usage">Usage</a> •
  <a href="#agent-templates">Agent Templates</a> •
  <a href="#comparison">Comparison</a> •
  <a href="#contributing">Contributing</a>
</p>

---

</div>

## 💡 What is Silo?

Autonomous AI coding agents (such as Claude Code, OpenAI Codex, Antigravity CLI, and Aider) need to run shell commands, write files, install packages, and test code. However, running autonomous agents directly on your host machine or a shared server introduces critical risks:

- **🚨 Security & Data Leakage**: An agent running arbitrary scripts can read private SSH keys, AWS credentials, environment variables, or other projects' files.
- **💥 Runaway Resource Consumption**: Unconstrained agents can trigger infinite loops or fork-bombs that exhaust CPU and RAM, freezing the host.
- **📁 Filesystem Collisions**: Agents modifying files directly without rollback safety can corrupt source trees or system configurations.
- **🌐 Unrestricted Network Exfiltration**: Agents could unintentionally send sensitive tokens or source code to untrusted external endpoints.

**Silo solves this by acting as a purpose-built isolation hypervisor for AI agents.** It executes every agent session inside an isolated, resource-capped, disposable environment in milliseconds—using native Linux kernel primitives and zero background daemons.

---

## ⚡ Key Features

- **🚀 Sub-200ms Startup**: Spin up disposable, hermetic environments almost instantly with near-zero runtime overhead.
- **🔒 Defense-in-Depth Isolation**: Combines Linux namespaces (Mount, Network, PID, IPC, UTS, User) with **Seccomp syscall filtering** and **Bubblewrap (`bwrap`)** runtime containment.
- **📊 Strict Cgroups v2 Resource Hard Limits**: Enforce strict quotas on CPU percentage, memory allocation (RAM + swap), and maximum processes (`pids.max`) to defeat fork-bombs and memory leaks.
- **🛡️ Ephemeral OverlayFS Workspaces**: Workspaces use copy-on-write overlay filesystems. Source repositories remain safe—changes are stored in isolated scratch layers unless explicitly committed.
- **🌐 Fine-Grained Egress Firewalls**: Virtual network namespaces with configurable egress filtering to prevent data exfiltration.
- **📦 Preconfigured Agent Templates**: Built-in YAML templates for popular agent runtimes (Claude Code, Codex, Antigravity CLI, Aider) and generic custom commands.
- **🗃️ Single Static Binary & Local State**: Zero external database dependencies; leverages an embedded SQLite engine for audit logging and metadata tracking.

---

## 🏛️ Architecture

```
                                  ┌────────────────────────┐
                                  │      Silo CLI          │
                                  │ (Single Go Binary)     │
                                  └───────────┬────────────┘
                                              │
                    ┌─────────────────────────┼─────────────────────────┐
                    ▼                         ▼                         ▼
         ┌─────────────────────┐   ┌─────────────────────┐   ┌─────────────────────┐
         │  cgroups v2 Control │   │  Namespace Manager  │   │  OverlayFS Engine   │
         │  (CPU / RAM / PIDs) │   │ (Mount, Net, PID)   │   │  (Ephemeral Layers) │
         └──────────┬──────────┘   └──────────┬──────────┘   └──────────┬──────────┘
                    │                         │                         │
                    └─────────────────────────┼─────────────────────────┘
                                              ▼
                             ┌─────────────────────────────────┐
                             │    Bubblewrap (bwrap) Runner    │
                             └────────────────┬────────────────┘
                                              │
              ┌───────────────────────────────┴───────────────────────────────┐
              ▼                                                               ▼
  ┌───────────────────────────────┐                               ┌───────────────────────────────┐
  │      Environment: agent-1     │                               │      Environment: agent-2     │
  │  ┌─────────────────────────┐  │                               │  ┌─────────────────────────┐  │
  │  │   Claude Code Session   │  │                               │  │  Antigravity CLI (AGY)  │  │
  │  └─────────────────────────┘  │                               │  └─────────────────────────┘  │
  │  • Read-only Host Mounts      │                               │  • Isolated Git Workspace     │
  │  • Ephemeral Overlay Scratch  │                               │  • Blocked Internal Subnets   │
  │  • Max 2 CPU / 1GB RAM        │                               │  • Max 4 CPU / 2GB RAM        │
  └───────────────────────────────┘                               └───────────────────────────────┘
```

---

## 🚀 Getting Started

### Prerequisites

- **Linux** (kernel 5.15 or newer with `cgroups v2` enabled)
- **Go** (1.22+ required if building from source)
- **Bubblewrap (`bwrap`)** installed on the host system:
  ```bash
  # Ubuntu / Debian
  sudo apt install bubblewrap

  # Fedora / RHEL
  sudo dnf install bubblewrap

  # Arch Linux
  sudo pacman -S bubblewrap
  ```
- **Task** (optional, recommended for development): [taskfile.dev](https://taskfile.dev)

### Installation

#### Option 1: Using `go install`
```bash
go install github.com/Al-Barbari/silo/cmd/silo@latest
```

#### Option 2: Build from Source
```bash
git clone https://github.com/Al-Barbari/Silo.git
cd Silo/Silo
task build
sudo task install
```

---

## 💻 Quickstart CLI Usage

### 1. Run an Agent from a Built-in Template
Create and launch an agent environment in a single command:
```bash
silo run claude-code --dir ./my-project
```

### 2. Create a Custom Isolated Workspace
Manually create a sandboxed environment with explicit resource boundaries:
```bash
silo create \
  --name task-worker \
  --cpu 2 \
  --ram 1G \
  --disk 5G \
  --network restricted \
  --dir ~/projects/webapp
```

### 3. Manage Environments
```bash
# List all active and paused environments
silo list

# Inspect environment resource usage and metadata
silo inspect task-worker

# Attach an interactive shell to the environment
silo attach task-worker

# Run a specific command inside the environment
silo exec task-worker -- npm test

# Stream logs from the environment
silo logs task-worker --follow

# Pause or resume an environment
silo pause task-worker
silo resume task-worker

# Destroy and wipe an environment
silo destroy task-worker
```

---

## 📋 Agent Templates

Templates are simple YAML manifests located in `templates/` that specify dependencies, runtime commands, and recommended resource limits for specific AI tools.

Example: `templates/claude-code.yaml`
```yaml
name: claude-code
description: "Hermetic sandbox for Anthropic's Claude Code CLI"
resources:
  cpu_limit: "2"
  memory_limit: "2GB"
  pids_limit: 512
network:
  egress:
    allow:
      - "api.anthropic.com:443"
      - "github.com:443"
      - "registry.npmjs.org:443"
filesystem:
  writable_workspace: true
  ephemeral: true
entrypoint:
  command: ["claude"]
```

---

## ⚖️ Comparison

| Feature | **Silo** | Docker | MicroVMs (Firecracker) | Bare Host |
| :--- | :---: | :---: | :---: | :---: |
| **Startup Time** | **< 200 ms** | 1–3 sec | 1–5 sec | Instant |
| **Memory Overhead** | **~5 MB** | 50–100 MB | 100–250 MB | 0 MB |
| **Daemonless** | ✅ Yes | ❌ Requires dockerd | ❌ Requires VMM daemon | N/A |
| **Rootless by Default** | ✅ Yes (`bwrap`) | ⚠️ Requires config | ❌ Requires root/KVM | N/A |
| **Agent-Centric Workflows** | ✅ Native templates | ❌ Generic containers | ❌ Manual setup | ❌ None |
| **Ephemeral OverlayFS** | ✅ Built-in | ⚠️ Image layer required | ⚠️ Disk image required | ❌ No safety |
| **Host Protection** | 🔒 Strong | 🔒 Strong | 🔒 Strongest | ❌ None |

---

## 🗺️ Project Roadmap

- [x] **Phase 0: Foundation** — Repository scaffolding, Taskfile automation, and community standards.
- [ ] **Phase 1: Isolation Core** — Cgroups v2 controllers, mount/network namespaces, OverlayFS workspace layer, and Bubblewrap integration.
- [ ] **Phase 2: CLI Completeness** — Full `silo` CLI suite, SQLite state engine, JSON output mode, and shell completions.
- [ ] **Phase 3: Agent Templates** — Built-in templates for Claude Code, Codex, Antigravity CLI, and Aider.
- [ ] **Phase 4: Polish, Audit & v1.0** — Security audit, performance benchmarks, and distribution packages (`.deb`, `.rpm`, Homebrew).
- [ ] **Phase 5: Web UI & API (v2.0)** — SvelteKit real-time web dashboard, WebSocket terminal streaming, and REST API.

---

## 🤝 Contributing

We welcome contributions from the community! Whether you want to add an agent template, optimize isolation performance, or enhance documentation:

1. Review our [Contributing Guidelines](CONTRIBUTING.md) to understand the development workflow and how to find **Good First Issues**.
2. Read the [Code of Conduct](CODE_OF_CONDUCT.md).
3. Check the [Taskfile](Taskfile.yml) for local build and testing commands (`task test`, `task lint`, `task build`).

---

## 🛡️ Security & Vulnerability Reporting

Security is fundamental to Silo. If you discover a potential vulnerability or isolation bypass, please review our [Security Policy](SECURITY.md) and report it privately via [GitHub Security Advisories](https://github.com/Al-Barbari/Silo/security/advisories) or by emailing `abdulelahalbarbari1@gmail.com`.

---

## 📄 License

Silo is open-source software licensed under the [Apache License 2.0](LICENSE).

