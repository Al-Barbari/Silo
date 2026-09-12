// Package network manages network namespaces, veth interfaces, and egress firewall rules.
package network

// EgressPolicy defines outbound traffic rules for an isolated environment.
type EgressPolicy struct {
	AllowList []string `json:"allow"`
	BlockList []string `json:"block"`
}

// Manager defines the interface for environment network isolation.
type Manager interface {
	SetupNetNS(envID string, policy EgressPolicy) error
	TeardownNetNS(envID string) error
}
