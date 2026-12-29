package backend

import (
	"strings"
	"testing"
	"time"

	"github.com/twsnmp/twsnmpfk/datastore"
)

func TestHashContentAndComputeLineDiff(t *testing.T) {
	h1 := HashContent("hostname router1\ninterface eth0\n")
	h2 := HashContent("hostname router1\ninterface eth0\n")
	h3 := HashContent("hostname router2\ninterface eth0\n")

	if h1 == "" || h1 != h2 {
		t.Fatalf("expected identical hashes, got %q vs %q", h1, h2)
	}
	if h1 == h3 {
		t.Fatalf("expected different hashes for different contents")
	}

	diff := ComputeLineDiff("line1\nline2\nline3", "line1\nline2-mod\nline3\nline4")
	if !strings.Contains(diff, "- line2") || !strings.Contains(diff, "+ line2-mod") || !strings.Contains(diff, "+ line4") {
		t.Fatalf("unexpected diff output:\n%s", diff)
	}

	emptyDiff := ComputeLineDiff("same\nlines", "same\nlines")
	if emptyDiff != "" {
		t.Fatalf("expected empty diff for identical texts, got %q", emptyDiff)
	}
}

func TestResolveSSHConfigPasswordPriority(t *testing.T) {
	// Independent SSHPassword should succeed even when SNMP Password is empty
	n1 := &datastore.NodeEnt{
		Name:        "n1",
		IP:          "192.168.1.30",
		SSHUser:     "sshadmin",
		SSHPassword: "ssh-only-secret",
	}
	cfg1, err := ResolveSSHConfig(n1, 5*time.Second)
	if err != nil {
		t.Fatalf("ResolveSSHConfig with SSHPassword failed: %v", err)
	}
	if cfg1.User != "sshadmin" {
		t.Errorf("expected user sshadmin, got %q", cfg1.User)
	}
	if len(cfg1.Auth) == 0 {
		t.Errorf("expected at least one auth method for SSHPassword")
	}

	// Legacy node with only Password set should fall back to Password
	n2 := &datastore.NodeEnt{
		Name:     "n2",
		IP:       "192.168.1.31",
		SSHUser:  "legacyadmin",
		Password: "legacy-secret",
	}
	cfg2, err := ResolveSSHConfig(n2, 5*time.Second)
	if err != nil {
		t.Fatalf("ResolveSSHConfig with legacy Password failed: %v", err)
	}
	if cfg2.User != "legacyadmin" {
		t.Errorf("expected user legacyadmin, got %q", cfg2.User)
	}
	if len(cfg2.Auth) == 0 {
		t.Errorf("expected at least one auth method for legacy Password fallback")
	}
}
