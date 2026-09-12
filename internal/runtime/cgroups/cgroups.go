// Package cgroups manages cgroups v2 resource controllers (CPU, memory, PIDs).
package cgroups

// ResourceLimits specifies resource bounds for an environment.
type ResourceLimits struct {
	CPUMax    string // e.g. "200000 100000" for 2 cores
	MemoryMax int64  // bytes
	PIDsMax   int64  // max process count
}

// Controller defines the interface for cgroup operations.
type Controller interface {
	Create(envID string, limits ResourceLimits) error
	AddProcess(envID string, pid int) error
	Update(envID string, limits ResourceLimits) error
	Delete(envID string) error
}
