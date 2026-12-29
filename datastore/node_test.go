package datastore

import (
	"context"
	"os"
	"sync"
	"testing"
)

func TestNodeImage(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_node_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	Init(ctx, td, wg)
	defer CloseDB()

	dummyNode := &NodeEnt{
		Name: "Test Node",
		IP:   "192.168.1.10",
	}
	if err := AddNode(dummyNode); err != nil {
		t.Fatalf("AddNode failed: %v", err)
	}
	nodeID := dummyNode.ID

	// 1. Initial should be empty
	if img := GetNodeImage(nodeID); img != "" {
		t.Errorf("expected empty image, got %s", img)
	}

	// 2. Save image
	testImg := "data:image/jpeg;base64,/9j/4AAQSkZJRgABAQEASABIAAD..."
	if err := SaveNodeImage(nodeID, testImg); err != nil {
		t.Fatalf("SaveNodeImage failed: %v", err)
	}
	if img := GetNodeImage(nodeID); img != testImg {
		t.Errorf("expected %s, got %s", testImg, img)
	}

	// 3. Clear image by saving empty string
	if err := SaveNodeImage(nodeID, ""); err != nil {
		t.Fatalf("SaveNodeImage clear failed: %v", err)
	}
	if img := GetNodeImage(nodeID); img != "" {
		t.Errorf("expected empty image after clear, got %s", img)
	}

	// 4. Save image again, then delete node
	if err := SaveNodeImage(nodeID, testImg); err != nil {
		t.Fatalf("SaveNodeImage failed: %v", err)
	}
	if err := DeleteNode(nodeID); err != nil {
		t.Fatalf("DeleteNode failed: %v", err)
	}
	if img := GetNodeImage(nodeID); img != "" {
		t.Errorf("expected image to be deleted when node deleted, got %s", img)
	}
}

func TestNodeSSHPasswordMigration(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_node_ssh_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	Init(ctx, td, wg)
	defer CloseDB()

	legacyNode := &NodeEnt{
		Name:     "Legacy SSH Node",
		IP:       "192.168.1.20",
		SnmpMode: "v2c",
		SSHUser:  "ops",
		Password: "legacy-password",
	}
	if err := AddNode(legacyNode); err != nil {
		t.Fatalf("AddNode legacy failed: %v", err)
	}

	independentNode := &NodeEnt{
		Name:        "Independent Node",
		IP:          "192.168.1.21",
		SnmpMode:    "v3authpriv",
		User:        "snmp-user",
		Password:    "snmp-password",
		SSHUser:     "ssh-user",
		SSHPassword: "ssh-password",
	}
	if err := AddNode(independentNode); err != nil {
		t.Fatalf("AddNode independent failed: %v", err)
	}

	v3KeyOnlySSHNode := &NodeEnt{
		Name:     "SNMPv3 + Key-Only SSH Node",
		IP:       "192.168.1.22",
		SnmpMode: "v3authpriv",
		User:     "snmp-user",
		Password: "snmp-only-password",
		SSHUser:  "ssh-key-user",
	}
	if err := AddNode(v3KeyOnlySSHNode); err != nil {
		t.Fatalf("AddNode v3KeyOnlySSHNode failed: %v", err)
	}

	// Reload from bbolt into memory
	nodes.Delete(legacyNode.ID)
	nodes.Delete(independentNode.ID)
	nodes.Delete(v3KeyOnlySSHNode.ID)
	if err := loadMapData(); err != nil {
		t.Fatalf("loadMapData failed: %v", err)
	}

	gotLegacy := GetNode(legacyNode.ID)
	if gotLegacy == nil {
		t.Fatalf("legacy node not loaded")
	}
	if gotLegacy.SSHPassword != "legacy-password" {
		t.Errorf("expected legacy SSHPassword to inherit Password, got %q", gotLegacy.SSHPassword)
	}

	gotInd := GetNode(independentNode.ID)
	if gotInd == nil {
		t.Fatalf("independent node not loaded")
	}
	if gotInd.Password != "snmp-password" || gotInd.SSHPassword != "ssh-password" {
		t.Errorf("expected independent passwords preserved, got Password=%q SSHPassword=%q", gotInd.Password, gotInd.SSHPassword)
	}

	gotV3KeyOnly := GetNode(v3KeyOnlySSHNode.ID)
	if gotV3KeyOnly == nil {
		t.Fatalf("v3KeyOnlySSHNode not loaded")
	}
	if gotV3KeyOnly.SSHPassword != "" {
		t.Errorf("expected SNMPv3 password not to leak into empty SSHPassword, got %q", gotV3KeyOnly.SSHPassword)
	}
}
