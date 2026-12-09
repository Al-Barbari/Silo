package seccomp

import (
	"encoding/json"
	"fmt"
)

// Action defines the seccomp filter action for a rule.
type Action string

const (
	ActionAllow Action = "SCMP_ACT_ALLOW"
	ActionErrno Action = "SCMP_ACT_ERRNO"
	ActionKill  Action = "SCMP_ACT_KILL_PROCESS"
)

// Rule defines a syscall filtering rule.
type Rule struct {
	Names  []string `json:"names"`
	Action Action   `json:"action"`
}

// Policy represents an OCI-compatible seccomp filter policy.
type Policy struct {
	DefaultAction Action   `json:"defaultAction"`
	Architectures []string `json:"architectures"`
	Syscalls      []Rule   `json:"syscalls"`
}

// ProfileLoader implements Loader for built-in Seccomp profiles.
type ProfileLoader struct{}

var _ Loader = (*ProfileLoader)(nil)

// NewProfileLoader returns a ProfileLoader.
func NewProfileLoader() *ProfileLoader {
	return &ProfileLoader{}
}

var blockedDangerousSyscalls = []string{
	"bpf",
	"delete_module",
	"finit_module",
	"init_module",
	"kexec_file_load",
	"kexec_load",
	"keyctl",
	"mount",
	"open_by_handle_at",
	"pivot_root",
	"ptrace",
	"reboot",
	"setns",
	"swapon",
	"swapoff",
	"umount2",
	"unshare",
	"userfaultfd",
}

// GetPolicy returns the seccomp Policy for the requested Profile.
func (l *ProfileLoader) GetPolicy(p Profile) (*Policy, error) {
	switch p {
	case ProfileStrict:
		return &Policy{
			DefaultAction: ActionErrno,
			Architectures: []string{"SCMP_ARCH_X86_64", "SCMP_ARCH_AARCH64"},
			Syscalls: []Rule{
				{
					Names: []string{
						"read", "write", "openat", "close", "fstat", "newfstatat",
						"mmap", "mprotect", "munmap", "brk", "rt_sigaction", "rt_sigprocmask",
						"rt_sigreturn", "ioctl", "pread64", "pwrite64", "readv", "writev",
						"access", "pipe2", "dup", "dup2", "dup3", "getpid", "getuid",
						"geteuid", "getgid", "getegid", "clone", "clone3", "fork", "vfork",
						"execve", "exit", "exit_group", "wait4", "uname", "fcntl",
						"getcwd", "chdir", "mkdirat", "unlinkat", "renameat2", "getdents64",
						"clock_gettime", "futex", "set_tid_address", "set_robust_list",
						"rseq", "prlimit64", "getrandom",
					},
					Action: ActionAllow,
				},
			},
		}, nil
	case ProfileStandard:
		return &Policy{
			DefaultAction: ActionAllow,
			Architectures: []string{"SCMP_ARCH_X86_64", "SCMP_ARCH_AARCH64"},
			Syscalls: []Rule{
				{
					Names:  blockedDangerousSyscalls,
					Action: ActionErrno,
				},
			},
		}, nil
	default:
		return nil, fmt.Errorf("unknown seccomp profile %q", p)
	}
}

// LoadProfile validates and prepares the requested seccomp profile.
func (l *ProfileLoader) LoadProfile(p Profile) error {
	_, err := l.GetPolicy(p)
	return err
}

// ExportJSON serializes the seccomp policy for the given profile to JSON.
func (l *ProfileLoader) ExportJSON(p Profile) ([]byte, error) {
	pol, err := l.GetPolicy(p)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(pol, "", "  ")
}
