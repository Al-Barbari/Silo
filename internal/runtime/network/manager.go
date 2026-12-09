package network

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
)

// Network isolation mode constants.
const (
	ModeIsolated   = "isolated"
	ModeRestricted = "restricted"
	ModeHost       = "host"
)

// PolicyManager implements Manager for network namespace & egress firewall configuration.
type PolicyManager struct {
	mu       sync.RWMutex
	policies map[string]EgressPolicy
}

var _ Manager = (*PolicyManager)(nil)

// NewPolicyManager creates a PolicyManager.
func NewPolicyManager() *PolicyManager {
	return &PolicyManager{
		policies: make(map[string]EgressPolicy),
	}
}

// ValidatePolicy checks that all allow/block rules are valid host:port or CIDR entries.
func ValidatePolicy(policy EgressPolicy) error {
	for _, rule := range append(append([]string{}, policy.AllowList...), policy.BlockList...) {
		if err := validateRule(rule); err != nil {
			return err
		}
	}
	return nil
}

func validateRule(rule string) error {
	rule = strings.TrimSpace(rule)
	if rule == "" {
		return fmt.Errorf("egress rule cannot be empty")
	}
	if strings.Contains(rule, "/") {
		if _, _, err := net.ParseCIDR(rule); err != nil {
			return fmt.Errorf("invalid CIDR rule %q: %w", rule, err)
		}
		return nil
	}
	host, portStr, err := net.SplitHostPort(rule)
	if err != nil {
		return fmt.Errorf("invalid host:port rule %q: %w", rule, err)
	}
	if host == "" {
		return fmt.Errorf("empty host in rule %q", rule)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("invalid port in rule %q", rule)
	}
	return nil
}

// SetupNetNS validates and registers the egress policy for an environment.
func (m *PolicyManager) SetupNetNS(envID string, policy EgressPolicy) error {
	if envID == "" {
		return fmt.Errorf("envID cannot be empty")
	}
	if err := ValidatePolicy(policy); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.policies[envID] = policy
	return nil
}

// TeardownNetNS removes the registered network policy for an environment.
func (m *PolicyManager) TeardownNetNS(envID string) error {
	if envID == "" {
		return fmt.Errorf("envID cannot be empty")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.policies, envID)
	return nil
}

// BuildNftablesRules renders deterministic nftables egress rules for a restricted netns.
func BuildNftablesRules(envID string, policy EgressPolicy) string {
	var b strings.Builder
	fmt.Fprintf(&b, "table inet silo_%s {\n", sanitizeIdent(envID))
	b.WriteString("  chain output {\n")
	b.WriteString("    type filter hook output priority 0; policy drop;\n")
	b.WriteString("    oifname \"lo\" accept\n")
	b.WriteString("    ct state established,related accept\n")
	for _, rule := range policy.BlockList {
		if strings.Contains(rule, "/") {
			fmt.Fprintf(&b, "    %s daddr %s drop\n", cidrAddrFamily(rule), rule)
		}
	}
	for _, rule := range policy.AllowList {
		if strings.Contains(rule, "/") {
			fmt.Fprintf(&b, "    %s daddr %s accept\n", cidrAddrFamily(rule), rule)
		} else if _, port, err := net.SplitHostPort(rule); err == nil {
			fmt.Fprintf(&b, "    tcp dport %s accept # %s\n", port, rule)
		}
	}
	b.WriteString("  }\n")
	b.WriteString("}\n")
	return b.String()
}

func cidrAddrFamily(cidr string) string {
	if strings.Contains(cidr, ":") {
		return "ip6"
	}
	return "ip"
}

func sanitizeIdent(s string) string {
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			return r
		}
		return '_'
	}, s)
}
