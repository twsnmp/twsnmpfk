package datastore

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestDeviceCatalogEmbeddedAndUserOverride(t *testing.T) {
	origDSPath := dspath
	defer func() {
		dspath = origDSPath
		ReloadDeviceCatalog()
	}()

	tmpDir := t.TempDir()
	dspath = tmpDir

	LoadDeviceCatalog()
	catalog := GetDeviceCatalog()
	if len(catalog) < 4 {
		t.Fatalf("expected at least 4 builtin devices, got %d", len(catalog))
	}

	// Verify EVE-NG target models exist
	for _, id := range []string{"cisco-iosv", "cisco-iosvl2-4p", "cisco-iosvl2-8p", "arista-veos-lab"} {
		m := GetDeviceModel(id)
		if m == nil {
			t.Fatalf("expected builtin model %q to exist", id)
		}
		if m.Source != "builtin" {
			t.Fatalf("expected model %q source=builtin, got %q", id, m.Source)
		}
		if len(m.Ports) == 0 {
			t.Fatalf("expected model %q to have ports", id)
		}
	}

	// Add user override + brand new user device + invalid JSON (should be skipped safely)
	userDir := filepath.Join(tmpDir, "devices")
	if err := os.MkdirAll(userDir, 0750); err != nil {
		t.Fatalf("mkdir devices: %v", err)
	}
	overrideJSON := `{
		"schemaVersion": 1,
		"id": "cisco-iosv",
		"vendor": "Cisco",
		"model": "IOSv Custom Override",
		"aspectRatio": 6.0,
		"ports": [
			{"id": "gi0/0", "label": "G0", "x": 0.5, "y": 0.5}
		]
	}`
	if err := os.WriteFile(filepath.Join(userDir, "override.json"), []byte(overrideJSON), 0600); err != nil {
		t.Fatalf("write override: %v", err)
	}
	customJSON := `[{
		"schemaVersion": 1,
		"id": "custom-lab-sw",
		"vendor": "Lab",
		"model": "Custom Switch",
		"aspectRatio": 9.0,
		"ports": [
			{"id": "eth1", "label": "1", "x": 0.2, "y": 0.5}
		]
	}]`
	if err := os.WriteFile(filepath.Join(userDir, "custom.json"), []byte(customJSON), 0600); err != nil {
		t.Fatalf("write custom: %v", err)
	}
	if err := os.WriteFile(filepath.Join(userDir, "broken.json"), []byte("{not valid json"), 0600); err != nil {
		t.Fatalf("write broken: %v", err)
	}

	ReloadDeviceCatalog()

	ov := GetDeviceModel("cisco-iosv")
	if ov == nil || ov.Source != "user" || ov.Model != "IOSv Custom Override" {
		t.Fatalf("expected cisco-iosv to be overridden by user definition, got %+v", ov)
	}
	custom := GetDeviceModel("custom-lab-sw")
	if custom == nil || custom.Source != "user" || custom.AspectRatio != 9.0 {
		t.Fatalf("expected custom-lab-sw to be loaded, got %+v", custom)
	}

	// Verify user image precedence
	imgDir := filepath.Join(userDir, "images")
	if err := os.MkdirAll(imgDir, 0750); err != nil {
		t.Fatalf("mkdir images: %v", err)
	}
	if err := os.WriteFile(filepath.Join(imgDir, "custom-lab-sw.png"), []byte("fake-png"), 0600); err != nil {
		t.Fatalf("write fake png: %v", err)
	}
	b, ext, err := ReadDeviceImage("custom-lab-sw")
	if err != nil || ext != ".png" || string(b) != "fake-png" {
		t.Fatalf("unexpected ReadDeviceImage result: len=%d ext=%q err=%v", len(b), ext, err)
	}
	if m := GetDeviceModel("custom-lab-sw"); m == nil || !m.HasImage {
		t.Fatalf("expected custom-lab-sw HasImage=true")
	}

	// DeleteUserDeviceModel should remove both JSON and image
	if err := SaveUserDeviceDef(&DeviceCatalogEnt{
		ID:          "temp-custom-del",
		Vendor:      "Test",
		Model:       "Temp",
		AspectRatio: 8.0,
	}); err != nil {
		t.Fatalf("SaveUserDeviceDef: %v", err)
	}
	if err := os.WriteFile(filepath.Join(imgDir, "temp-custom-del.png"), []byte("img"), 0600); err != nil {
		t.Fatalf("write temp png: %v", err)
	}
	ReloadDeviceCatalog()
	if m := GetDeviceModel("temp-custom-del"); m == nil || !m.HasImage {
		t.Fatalf("expected temp-custom-del with image before delete")
	}
	if err := DeleteUserDeviceModel("temp-custom-del"); err != nil {
		t.Fatalf("DeleteUserDeviceModel: %v", err)
	}
	if m := GetDeviceModel("temp-custom-del"); m != nil {
		t.Fatalf("expected temp-custom-del to be deleted, still got %+v", m)
	}
	if p := FindUserDeviceImagePath("temp-custom-del"); p != "" {
		t.Fatalf("expected temp-custom-del image to be deleted, still exists at %s", p)
	}
}

func TestIsValidDeviceID(t *testing.T) {
	valid := []string{"cisco-iosv", "yamaha_rtx830", "sw.1", "a"}
	for _, id := range valid {
		if !IsValidDeviceID(id) {
			t.Errorf("expected %q to be valid", id)
		}
	}
	invalid := []string{"", "../etc/passwd", "Cisco-IOSv", "a/b", "-bad", "has space"}
	for _, id := range invalid {
		if IsValidDeviceID(id) {
			t.Errorf("expected %q to be invalid", id)
		}
	}
}

func TestCheckNetworkDeviceMode(t *testing.T) {
	LoadDeviceCatalog()
	n := &NetworkEnt{
		ID:            "net1",
		IP:            "10.100.1.2",
		DisplayMode:   "device",
		DeviceModelID: "cisco-iosv",
		ImageWidth:    450,
	}
	checkNetwork(n)
	if n.W != 450 {
		t.Fatalf("expected W=450, got %d", n.W)
	}
	// aspectRatio=7.5 => panelH=max(86, 60)=86 => H = 24 + 86 + 8 = 118
	if n.H != 118 {
		t.Fatalf("expected H=118, got %d", n.H)
	}

	// Grid mode must remain unchanged
	g := &NetworkEnt{
		ID:          "net2",
		IP:          "10.100.1.3",
		DisplayMode: "grid",
		Ports: []PortEnt{
			{ID: "1", X: 0, Y: 0},
			{ID: "2", X: 5, Y: 1},
		},
	}
	checkNetwork(g)
	if g.W != (5+1)*45+20 || g.H != (1+1)*55+12+20 {
		t.Fatalf("grid mode dimensions changed unexpectedly: W=%d H=%d", g.W, g.H)
	}
}

func TestAllBuiltinDeviceCatalogsValid(t *testing.T) {
	origDSPath := dspath
	defer func() {
		dspath = origDSPath
		ReloadDeviceCatalog()
	}()
	dspath = t.TempDir()
	LoadDeviceCatalog()

	catalog := GetDeviceCatalog()
	if len(catalog) < 35 {
		t.Fatalf("expected at least 35 builtin models, got %d", len(catalog))
	}

	seenIDs := map[string]bool{}
	for _, d := range catalog {
		if !IsValidDeviceID(d.ID) {
			t.Errorf("invalid builtin device id: %q", d.ID)
		}
		if seenIDs[d.ID] {
			t.Errorf("duplicate device id: %q", d.ID)
		}
		seenIDs[d.ID] = true
		if d.Vendor == "" || d.Model == "" {
			t.Errorf("device %q missing vendor or model", d.ID)
		}
		if d.AspectRatio <= 0 {
			t.Errorf("device %q invalid aspectRatio: %v", d.ID, d.AspectRatio)
		}
		if len(d.Ports) == 0 {
			t.Errorf("device %q has no ports", d.ID)
		}
		seenPorts := map[string]bool{}
		for _, p := range d.Ports {
			if p.ID == "" {
				t.Errorf("device %q has port with empty id", d.ID)
			}
			if seenPorts[p.ID] {
				t.Errorf("device %q has duplicate port id %q", d.ID, p.ID)
			}
			seenPorts[p.ID] = true
			if p.X < 0 || p.X > 1 || p.Y < 0 || p.Y > 1 {
				t.Errorf("device %q port %q out of bounds: (%v, %v)", d.ID, p.ID, p.X, p.Y)
			}
		}
		for _, pat := range d.Match.SNMP.SysDescr {
			if _, err := regexp.Compile(pat); err != nil {
				t.Errorf("device %q invalid sysDescr regex %q: %v", d.ID, pat, err)
			}
		}
		for _, pat := range d.Match.SNMP.EntPhysicalModelName {
			if _, err := regexp.Compile(pat); err != nil {
				t.Errorf("device %q invalid entPhysicalModelName regex %q: %v", d.ID, pat, err)
			}
		}
		for _, pat := range d.Match.GNMI.PartNo {
			if _, err := regexp.Compile(pat); err != nil {
				t.Errorf("device %q invalid gnmi partNo regex %q: %v", d.ID, pat, err)
			}
		}
		if d.Match.SSH.Pattern != "" {
			if _, err := regexp.Compile(d.Match.SSH.Pattern); err != nil {
				t.Errorf("device %q invalid ssh regex %q: %v", d.ID, d.Match.SSH.Pattern, err)
			}
		}
	}
}
