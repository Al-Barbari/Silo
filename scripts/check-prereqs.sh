#!/usr/bin/env bash
# Silo — Host Prerequisite Check Script
# Verifies Linux kernel, cgroups v2, and bubblewrap runtime readiness.

set -euo pipefail

echo "========================================"
echo "   Silo — Host Prerequisite Checker    "
echo "========================================"

# 1. OS Check
OS="$(uname -s)"
if [ "$OS" != "Linux" ]; then
    echo "❌ OS: $OS (Silo requires Linux)"
    exit 1
fi
echo "✅ OS: Linux ($(uname -r))"

# 2. Kernel Version Check (Recommend >= 5.15)
KERNEL_MAJOR=$(uname -r | cut -d. -f1)
KERNEL_MINOR=$(uname -r | cut -d. -f2)
if [ "$KERNEL_MAJOR" -lt 5 ] || ([ "$KERNEL_MAJOR" -eq 5 ] && [ "$KERNEL_MINOR" -lt 15 ]); then
    echo "⚠️  Kernel: $(uname -r) (Linux 5.15+ strongly recommended for unprivileged OverlayFS & cgroups v2)"
else
    echo "✅ Kernel: $(uname -r) (Compatible)"
fi

# 3. Cgroups v2 Check
if [ -f "/sys/fs/cgroup/cgroup.controllers" ]; then
    echo "✅ Cgroups: v2 unified hierarchy detected"
else
    echo "⚠️  Cgroups: v2 unified hierarchy not found at /sys/fs/cgroup/cgroup.controllers"
fi

# 4. Bubblewrap Check
if command -v bwrap >/dev/null 2>&1; then
    BWRAP_VERSION=$(bwrap --version 2>&1 || true)
    echo "✅ Bubblewrap: Found ($BWRAP_VERSION)"
else
    echo "⚠️  Bubblewrap (bwrap): Not found in PATH (Install via 'sudo apt install bubblewrap' or equivalent)"
fi

# 5. Go Toolchain Check
if command -v go >/dev/null 2>&1; then
    GO_VERSION=$(go version)
    echo "✅ Go: $GO_VERSION"
else
    echo "ℹ️  Go: Not installed (required only for building from source)"
fi

echo "========================================"
echo "Prerequisite check completed."

