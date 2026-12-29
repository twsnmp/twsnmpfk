package main

import (
	"context"
	"os"
	"sync"
	"testing"

	"github.com/twsnmp/twsnmpfk/datastore"
)

func TestGetGNMINodeAndGetNodeForNetwork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	td, err := os.MkdirTemp("", "twsnmpfk_gnmi_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(td)

	wg := &sync.WaitGroup{}
	datastore.Init(ctx, td, wg)

	node := &datastore.NodeEnt{
		Name:         "Router1",
		IP:           "192.168.1.1",
		GNMIPort:     "57400",
		GNMIEncoding: "json_ietf",
		GNMIUser:     "admin",
		GNMIPassword: "secret",
	}
	if err := datastore.AddNode(node); err != nil {
		t.Fatal(err)
	}

	nw := &datastore.NetworkEnt{
		Name:         "CoreSwitch1",
		IP:           "192.168.1.254",
		GNMIPort:     "6030",
		GNMIEncoding: "json",
		GNMIUser:     "gnmiuser",
		GNMIPassword: "gnmipassword",
	}
	if err := datastore.AddNetwork(nw); err != nil {
		t.Fatal(err)
	}

	gotNode := getGNMINode(node.ID)
	if gotNode == nil {
		t.Fatal("expected regular node, got nil")
	}
	if gotNode.Name != "Router1" || gotNode.GNMIPort != "57400" || gotNode.GNMIUser != "admin" || gotNode.GNMIPassword != "secret" {
		t.Errorf("unexpected regular node: %+v", gotNode)
	}

	netNodeID := "NET:" + nw.ID
	gotNet := getGNMINode(netNodeID)
	if gotNet == nil {
		t.Fatal("expected network node, got nil")
	}
	if gotNet.ID != netNodeID || gotNet.Name != "CoreSwitch1" || gotNet.IP != "192.168.1.254" ||
		gotNet.GNMIPort != "6030" || gotNet.GNMIEncoding != "json" ||
		gotNet.GNMIUser != "gnmiuser" || gotNet.GNMIPassword != "gnmipassword" {
		t.Errorf("unexpected network gNMI node: %+v", gotNet)
	}

	app := &App{}
	gotAppNode := app.GetNode(netNodeID)
	if gotAppNode.ID != netNodeID || gotAppNode.Name != "CoreSwitch1" || gotAppNode.IP != "192.168.1.254" ||
		gotAppNode.GNMIPort != "6030" || gotAppNode.GNMIEncoding != "json" {
		t.Errorf("unexpected App.GetNode for network: %+v", gotAppNode)
	}

	if missing := getGNMINode("NET:nonexistent"); missing != nil {
		t.Errorf("expected nil for missing network node, got %+v", missing)
	}
	if missing := getGNMINode("nonexistent"); missing != nil {
		t.Errorf("expected nil for missing node, got %+v", missing)
	}
}
