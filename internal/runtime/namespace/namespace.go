// Package namespace handles Linux namespace configurations (Mount, Net, PID, IPC, UTS, User).
package namespace

// Config describes namespace isolation parameters.
type Config struct {
	MountNamespace   bool
	NetworkNamespace bool
	PIDNamespace     bool
	IPCNamespace     bool
	UTSNamespace     bool
	UserNamespace    bool
}

// DefaultConfig returns the standard strict namespace configuration for Silo sandboxes.
func DefaultConfig() Config {
	return Config{
		MountNamespace:   true,
		NetworkNamespace: true,
		PIDNamespace:     true,
		IPCNamespace:     true,
		UTSNamespace:     true,
		UserNamespace:    true,
	}
}
