package backend

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/twsnmp/twsnmpfk/datastore"
	"golang.org/x/crypto/ssh"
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

func TestResolveSSHConfigTOFUHostKeyPreservesEntity(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_sshops_tofu_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	datastore.Init(ctx, td, wg)

	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sshPub, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	wantKey := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(sshPub)))

	// 1. Existing NodeEnt: partial temporary NodeEnt must only update PublicKey without zeroing X/Y/Icon/State/SNMP
	origNode := &datastore.NodeEnt{
		Name:      "SW-DIST-IOS.lab.local",
		IP:        "10.100.10.12",
		X:         760,
		Y:         100,
		Icon:      "router",
		State:     "normal",
		Descr:     "Cisco IOS Router",
		SnmpMode:  "v2c",
		Community: "public",
		SSHUser:   "twsnmp",
	}
	if err := datastore.AddNode(origNode); err != nil {
		t.Fatal(err)
	}

	tempNode := &datastore.NodeEnt{
		ID:          origNode.ID,
		Name:        origNode.Name,
		IP:          origNode.IP,
		SSHUser:     "twsnmp",
		SSHPassword: "secret",
	}
	cfg, err := ResolveSSHConfig(tempNode, 5*time.Second)
	if err != nil {
		t.Fatalf("ResolveSSHConfig failed: %v", err)
	}
	if err := cfg.HostKeyCallback("10.100.10.12:22", &net.TCPAddr{IP: net.ParseIP("10.100.10.12"), Port: 22}, sshPub); err != nil {
		t.Fatalf("HostKeyCallback failed: %v", err)
	}

	gotNode := datastore.GetNode(origNode.ID)
	if gotNode == nil {
		t.Fatalf("expected existing node %s to remain present", origNode.ID)
	}
	if gotNode.PublicKey != wantKey {
		t.Errorf("PublicKey = %q, want %q", gotNode.PublicKey, wantKey)
	}
	if gotNode.X != 760 || gotNode.Y != 100 {
		t.Errorf("coordinates corrupted: got (%d, %d), want (760, 100)", gotNode.X, gotNode.Y)
	}
	if gotNode.Icon != "router" || gotNode.State != "normal" || gotNode.Descr != "Cisco IOS Router" || gotNode.SnmpMode != "v2c" || gotNode.Community != "public" {
		t.Errorf("node metadata corrupted: %+v", gotNode)
	}

	// 2. Existing NetworkEnt: temporary NodeEnt carrying NetworkEnt.ID must NOT create a ghost NodeEnt,
	// and should persist PublicKey on the NetworkEnt instead.
	origNet := &datastore.NetworkEnt{
		Name:    "SW-DIST-IOS.lab.local",
		IP:      "10.100.10.12",
		X:       1367,
		Y:       280,
		SSHUser: "twsnmp",
	}
	if err := datastore.AddNetwork(origNet); err != nil {
		t.Fatal(err)
	}

	tempNetNode := &datastore.NodeEnt{
		ID:          origNet.ID,
		Name:        origNet.Name,
		IP:          origNet.IP,
		SSHUser:     "twsnmp",
		SSHPassword: "secret",
	}
	cfgNet, err := ResolveSSHConfig(tempNetNode, 5*time.Second)
	if err != nil {
		t.Fatalf("ResolveSSHConfig for network failed: %v", err)
	}
	if err := cfgNet.HostKeyCallback("10.100.10.12:22", &net.TCPAddr{IP: net.ParseIP("10.100.10.12"), Port: 22}, sshPub); err != nil {
		t.Fatalf("HostKeyCallback for network failed: %v", err)
	}

	if ghost := datastore.GetNode(origNet.ID); ghost != nil {
		t.Fatalf("ghost NodeEnt created for network ID %s: %+v", origNet.ID, ghost)
	}
	gotNet := datastore.GetNetwork(origNet.ID)
	if gotNet == nil {
		t.Fatalf("expected network %s to remain present", origNet.ID)
	}
	if gotNet.PublicKey != wantKey {
		t.Errorf("network PublicKey = %q, want %q", gotNet.PublicKey, wantKey)
	}
	if gotNet.X != 1367 || gotNet.Y != 280 {
		t.Errorf("network coordinates corrupted: got (%d, %d), want (1367, 280)", gotNet.X, gotNet.Y)
	}

	// 3. Unknown ID must not create any ghost NodeEnt.
	tempUnknown := &datastore.NodeEnt{
		ID:          "nonexistent-id",
		Name:        "ghost",
		IP:          "10.100.10.99",
		SSHUser:     "twsnmp",
		SSHPassword: "secret",
	}
	cfgUnknown, err := ResolveSSHConfig(tempUnknown, 5*time.Second)
	if err != nil {
		t.Fatalf("ResolveSSHConfig for unknown failed: %v", err)
	}
	if err := cfgUnknown.HostKeyCallback("10.100.10.99:22", &net.TCPAddr{IP: net.ParseIP("10.100.10.99"), Port: 22}, sshPub); err != nil {
		t.Fatalf("HostKeyCallback for unknown failed: %v", err)
	}
	if ghost := datastore.GetNode("nonexistent-id"); ghost != nil {
		t.Fatalf("ghost NodeEnt created for unknown ID: %+v", ghost)
	}
}
