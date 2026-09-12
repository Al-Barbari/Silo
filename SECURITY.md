# Security Policy

At **Silo**, security is a foundational requirement. Silo is built specifically to contain and isolate autonomous and semi-autonomous AI coding agents, protecting the host system from unauthorized file access, network exfiltration, process tampering, and resource exhaustion.

We take all security vulnerability reports seriously and appreciate the efforts of the security research community to help keep Silo and its users safe.

---

## Supported Versions

During active initial development (v0.x), only the latest commit on the `main` branch is supported with security patches. Once stable versions (v1.0.0+) are released, supported versions will follow this schedule:

| Version | Supported          |
| ------- | ------------------ |
| 0.x     | :white_check_mark: (latest `main`) |
| < 0.1   | :x:                |

---

## Silo's Security Model & Isolation Boundaries

Silo establishes defense-in-depth isolation boundaries on Linux utilizing:
- **Namespaces**: Mount, Network, PID, IPC, UTS, and User namespaces to prevent host filesystem and process visibility.
- **Cgroups v2**: Strict enforcement of CPU, memory, max processes (`pids.max`), and swap boundaries to prevent Denial of Service (DoS) / fork bombs.
- **Filesystem Isolation**: Ephemeral OverlayFS layers ensuring changes made by agents do not persist to host directories without explicit mounting.
- **Network Boundaries**: Network namespaces with dedicated virtual ethernet pairs, packet filtering, and configurable egress firewalls.
- **System Call Filtering**: Seccomp BPF filters restricting dangerous kernel syscalls.
- **Unprivileged Runtime**: Bubblewrap (`bwrap`) rootless container execution where applicable.

### What is Considered a Security Vulnerability?

We consider the following as high-priority security vulnerabilities:
- **Sandbox escape**: Bypassing namespace, seccomp, or runtime boundaries to execute arbitrary code or access files on the host system without permission.
- **Host privilege escalation**: Gaining root or elevated capabilities on the host from inside a Silo sandbox.
- **Information disclosure / cross-tenant leakage**: An isolated environment reading data, environment variables, or secrets from another environment or unmounted host paths.
- **Uncontrolled resource starvation**: Bypassing cgroup v2 limits leading to complete host lockup or crash.

---

## Reporting a Vulnerability

⚠️ **DO NOT report security vulnerabilities through public GitHub issues, discussions, or pull requests.**

### How to Submit a Report

Please submit vulnerability reports privately using one of the following methods:

1. **GitHub Security Advisory (Recommended)**:
   Navigate to the [Security tab of the repository](https://github.com/Al-Barbari/Silo/security/advisories) and click **"Report a vulnerability"** to submit a private advisory.

2. **Direct Security Email**:
   If GitHub Security Advisories is unavailable, email the lead maintainer directly at:
   📧 **abdulelahalbarbari1@gmail.com** with the subject line `[SECURITY] Silo Vulnerability Report`.

### Information to Include

To help us triage and resolve the issue quickly, please include:
- A clear description of the vulnerability and its potential impact.
- Step-by-step instructions or a minimal Proof of Concept (PoC) script demonstrating the issue.
- Linux distribution, kernel version (`uname -r`), and system architecture (`amd64` / `arm64`).
- Any special runtime configurations, flags, or templates used.
- Any proposed remediation or patch, if available.

---

## Response & Disclosure Process

When a vulnerability is reported:

1. **Acknowledgment**: We will acknowledge receipt of your report within **48 hours**.
2. **Triage & Assessment**: We will validate and reproduce the findings within **5 business days** and determine the severity.
3. **Remediation**: A fix will be prepared and tested across supported Linux distributions in private branch/advisory.
4. **Coordinated Disclosure**: We will coordinate the release date with the reporter. A security advisory and patched release will be published simultaneously, crediting the reporter (unless anonymity is requested).

---

## Security Best Practices for Users

When running untrusted AI agents or arbitrary third-party code with Silo:
- **Keep Silo updated**: Always run the latest release with current kernel security patches.
- **Limit host mounts**: Only mount directories strictly necessary for the agent's task. Avoid mounting sensitive directories like `~/.ssh`, `~/.aws`, `/etc`, or `/var/run/docker.sock`.
- **Enforce egress rules**: Restrict internet access or whitelist only necessary API endpoints when running untrusted autonomous tasks.
- **Set resource quotas**: Always define reasonable CPU and memory limits to prevent runaway tasks from exhausting host memory.

---

Thank you for helping us keep the AI tooling ecosystem safe and secure!

