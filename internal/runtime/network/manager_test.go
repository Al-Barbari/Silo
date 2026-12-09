package network_test

import (
	"strings"
	"testing"

	"github.com/Al-Barbari/silo/internal/runtime/network"
)

func TestPolicyManager(t *testing.T) {
	mgr := network.NewPolicyManager()

	pol := network.EgressPolicy{
		AllowList: []string{"api.anthropic.com:443", "10.0.0.0/8", "fd00::/8"},
		BlockList: []string{"169.254.169.254/32"},
	}
	if err := mgr.SetupNetNS("env-1", pol); err != nil {
		t.Fatalf("SetupNetNS failed: %v", err)
	}

	rules := network.BuildNftablesRules("env-1", pol)
	if !strings.Contains(rules, "policy drop;") || !strings.Contains(rules, "tcp dport 443 accept") || !strings.Contains(rules, "ip6 daddr fd00::/8 accept") {
		t.Fatalf("unexpected nftables rules:\n%s", rules)
	}

	if err := mgr.TeardownNetNS("env-1"); err != nil {
		t.Fatalf("TeardownNetNS failed: %v", err)
	}
}

func TestValidatePolicy_Errors(t *testing.T) {
	bad := []network.EgressPolicy{
		{AllowList: []string{""}},
		{AllowList: []string{"invalid-no-port"}},
		{AllowList: []string{"example.com:99999"}},
		{BlockList: []string{"not-a-cidr/99"}},
	}
	for _, pol := range bad {
		if err := network.ValidatePolicy(pol); err == nil {
			t.Errorf("expected error for invalid policy %+v", pol)
		}
	}
}
