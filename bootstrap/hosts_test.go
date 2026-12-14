package bootstrap

import (
	"slices"
	"testing"
)

func TestTrustedHostsKeepsAppURLHost(t *testing.T) {
	t.Setenv("TRUSTED_HOSTS", "whisparr-hook.internal, 10.0.0.5")

	hosts := trustedHosts("https://velvet.example.com")

	want := []string{"whisparr-hook.internal", "10.0.0.5", "velvet.example.com", "*.velvet.example.com"}
	if !slices.Equal(hosts, want) {
		t.Fatalf("trustedHosts = %v, want %v", hosts, want)
	}
}

func TestTrustedHostsDefaultsToFramework(t *testing.T) {
	t.Setenv("TRUSTED_HOSTS", "")

	if hosts := trustedHosts("https://velvet.example.com"); hosts != nil {
		t.Fatalf("trustedHosts = %v, want nil", hosts)
	}
}
