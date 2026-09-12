//go:build linux

package isolation_test

import (
	"os"
	"runtime"
	"testing"
)

func TestIsolationPrerequisites(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Isolation tests require Linux kernel")
	}

	// Verify cgroups v2 mount or availability
	if _, err := os.Stat("/sys/fs/cgroup/cgroup.controllers"); os.IsNotExist(err) {
		t.Log("Note: cgroups v2 controller hierarchy not detected at standard path")
	}
}
