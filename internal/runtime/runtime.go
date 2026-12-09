// Package runtime provides core environment lifecycle management and isolation primitives.
package runtime

import (
	"context"
	"time"

	"github.com/Al-Barbari/silo/internal/runtime/namespace"
	"github.com/Al-Barbari/silo/internal/runtime/network"
)

// EnvironmentConfig defines the resource and isolation parameters for a sandbox environment.
type EnvironmentConfig struct {
	ID             string                `json:"id"`
	Name           string                `json:"name"`
	Workspace      string                `json:"workspace"`
	CPULimit       string                `json:"cpu_limit"`
	RAMLimit       string                `json:"ram_limit"`
	PIDsLimit      int                   `json:"pids_limit"`
	NetworkMode    string                `json:"network_mode,omitempty"`
	Egress         network.EgressPolicy  `json:"egress,omitempty"`
	Ephemeral      bool                  `json:"ephemeral,omitempty"`
	Writable       bool                  `json:"writable,omitempty"`
	BindMounts     []namespace.BindMount `json:"bind_mounts,omitempty"`
	Command        []string              `json:"command,omitempty"`
	SeccompProfile string                `json:"seccomp_profile,omitempty"`
	EnvVars        map[string]string     `json:"env_vars"`
	CreatedAt      time.Time             `json:"created_at"`
}

// Engine defines the interface for creating, executing, and tearing down isolated environments.
type Engine interface {
	Create(ctx context.Context, cfg *EnvironmentConfig) error
	Attach(ctx context.Context, id string) error
	Exec(ctx context.Context, id string, cmd []string) error
	Destroy(ctx context.Context, id string) error
}
