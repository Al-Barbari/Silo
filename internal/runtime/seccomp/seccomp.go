// Package seccomp provides system call filtering profiles and BPF loader interfaces.
package seccomp

// Profile represents a Seccomp profile name or configuration.
type Profile string

const (
	// ProfileStrict blocks all non-essential and dangerous system calls.
	ProfileStrict Profile = "strict"
	// ProfileStandard permits standard agent build and development system calls.
	ProfileStandard Profile = "standard"
)

// Loader handles compiling and applying seccomp profiles to isolated processes.
type Loader interface {
	LoadProfile(p Profile) error
}
