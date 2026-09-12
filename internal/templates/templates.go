// Package templates handles parsing, validating, and loading YAML agent manifests.
package templates

// Template represents the parsed YAML manifest for an agent environment.
type Template struct {
	Version     string           `yaml:"version"`
	Name        string           `yaml:"name"`
	Description string           `yaml:"description"`
	Runtime     RuntimeConfig    `yaml:"runtime"`
	Resources   ResourceConfig   `yaml:"resources"`
	Network     NetworkConfig    `yaml:"network"`
	Filesystem  FilesystemConfig `yaml:"filesystem"`
	Entrypoint  EntrypointConfig `yaml:"entrypoint"`
}

// RuntimeConfig specifies the low-level runner engine.
type RuntimeConfig struct {
	Runner string `yaml:"runner"`
}

// ResourceConfig defines limits on CPU, memory, and PIDs.
type ResourceConfig struct {
	CPULimit    string `yaml:"cpu_limit"`
	MemoryLimit string `yaml:"memory_limit"`
	PIDsLimit   int    `yaml:"pids_limit"`
}

// NetworkConfig defines isolation mode and egress rules.
type NetworkConfig struct {
	Mode   string `yaml:"mode"`
	Egress struct {
		Allow []string `yaml:"allow"`
		Block []string `yaml:"block"`
	} `yaml:"egress"`
}

// FilesystemConfig defines OverlayFS and mount settings.
type FilesystemConfig struct {
	WritableWorkspace bool        `yaml:"writable_workspace"`
	Ephemeral         bool        `yaml:"ephemeral"`
	BindMounts        []BindMount `yaml:"bind_mounts"`
}

// BindMount describes a host-to-sandbox directory mount.
type BindMount struct {
	Host    string `yaml:"host"`
	Sandbox string `yaml:"sandbox"`
	Mode    string `yaml:"mode"`
}

// EntrypointConfig defines the command launched inside the sandbox.
type EntrypointConfig struct {
	Command []string          `yaml:"command"`
	Args    []string          `yaml:"args"`
	Env     map[string]string `yaml:"env"`
}
