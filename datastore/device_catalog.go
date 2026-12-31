package datastore

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// DeviceStyleEnt defines parametric rendering colors and options for a device panel.
type DeviceStyleEnt struct {
	ChassisColor string `json:"chassisColor,omitempty"`
	BezelColor   string `json:"bezelColor,omitempty"`
	AccentColor  string `json:"accentColor,omitempty"`
	RackEars     bool   `json:"rackEars"`
	LabelText    string `json:"labelText,omitempty"`
}

// DeviceSNMPMatchEnt defines SNMP-based identification rules.
type DeviceSNMPMatchEnt struct {
	SysObjectIDs         []string `json:"sysObjectIDs,omitempty"`
	EntPhysicalModelName []string `json:"entPhysicalModelName,omitempty"`
	SysDescr             []string `json:"sysDescr,omitempty"`
	MinPorts             int      `json:"minPorts,omitempty"`
	MaxPorts             int      `json:"maxPorts,omitempty"`
}

// DeviceGNMIMatchEnt defines gNMI-based identification rules.
type DeviceGNMIMatchEnt struct {
	PartNo []string `json:"partNo,omitempty"`
}

// DeviceSSHMatchEnt defines SSH-based identification rules.
type DeviceSSHMatchEnt struct {
	Command string `json:"command,omitempty"`
	Pattern string `json:"pattern,omitempty"`
}

// DeviceMatchEnt groups all device identification rules.
type DeviceMatchEnt struct {
	SNMP DeviceSNMPMatchEnt `json:"snmp,omitempty"`
	GNMI DeviceGNMIMatchEnt `json:"gnmi,omitempty"`
	SSH  DeviceSSHMatchEnt  `json:"ssh,omitempty"`
}

// DeviceImageEnt holds optional bundled/custom image reference.
type DeviceImageEnt struct {
	File string `json:"file,omitempty"`
}

// DevicePortDefEnt describes a single physical port and its normalized panel coordinates.
type DevicePortDefEnt struct {
	ID                  string   `json:"id"`
	Label               string   `json:"label"`
	Aliases             []string `json:"aliases,omitempty"`
	Type                string   `json:"type,omitempty"` // "1000base-t" | "1000base-x-sfp" | "10gbase-x-sfpp" | "console" | ...
	X                   float64  `json:"x"`              // 0.0 - 1.0
	Y                   float64  `json:"y"`              // 0.0 - 1.0
	Row                 string   `json:"row,omitempty"`  // "top" | "bottom"
	CoordinatesVerified bool     `json:"coordinatesVerified,omitempty"`
}

// DeviceCatalogEnt represents one device definition in the catalog.
type DeviceCatalogEnt struct {
	SchemaVersion int                `json:"schemaVersion"`
	ID            string             `json:"id"`
	Vendor        string             `json:"vendor"`
	Model         string             `json:"model"`
	Category      string             `json:"category,omitempty"` // "switch" | "router" | "firewall"
	RackUnits     int                `json:"rackUnits,omitempty"`
	AspectRatio   float64            `json:"aspectRatio,omitempty"`
	Style         DeviceStyleEnt     `json:"style,omitempty"`
	Match         DeviceMatchEnt     `json:"match,omitempty"`
	Image         DeviceImageEnt     `json:"image,omitempty"`
	Ports         []DevicePortDefEnt `json:"ports,omitempty"`
	Source        string             `json:"source,omitempty"`   // "builtin" | "user"
	HasImage      bool               `json:"hasImage,omitempty"` // computed at load/query time
}

var (
	deviceCatalogMap  = map[string]*DeviceCatalogEnt{}
	deviceCatalogList = []*DeviceCatalogEnt{}
	deviceCatalogLock sync.RWMutex
	validDeviceIDRe   = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	deviceImageExts   = []string{".png", ".webp", ".jpg", ".jpeg", ".svg"}
)

// IsValidDeviceID validates that a device ID is safe for filenames and lookups.
func IsValidDeviceID(id string) bool {
	return validDeviceIDRe.MatchString(id)
}

// GetDeviceCatalogDir returns the user device catalog directory (<dspath>/devices).
func GetDeviceCatalogDir() string {
	if dspath == "" {
		return ""
	}
	return filepath.Join(dspath, "devices")
}

// GetDeviceImagesDir returns the user device images directory (<dspath>/devices/images).
func GetDeviceImagesDir() string {
	dir := GetDeviceCatalogDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "images")
}

// ParseDeviceDefsJSON parses either a single DeviceCatalogEnt JSON object or an array of them.
func ParseDeviceDefsJSON(data []byte) ([]*DeviceCatalogEnt, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("empty device catalog JSON")
	}
	if trimmed[0] == '[' {
		var list []*DeviceCatalogEnt
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, err
		}
		return list, nil
	}
	var single DeviceCatalogEnt
	if err := json.Unmarshal(trimmed, &single); err != nil {
		return nil, err
	}
	return []*DeviceCatalogEnt{&single}, nil
}

// ValidateDeviceDef validates and normalizes a device definition.
func ValidateDeviceDef(d *DeviceCatalogEnt) error {
	if d == nil {
		return fmt.Errorf("nil device definition")
	}
	d.ID = strings.TrimSpace(d.ID)
	if !IsValidDeviceID(d.ID) {
		return fmt.Errorf("invalid device id: %q (must match ^[a-z0-9][a-z0-9._-]{0,63}$)", d.ID)
	}
	if d.SchemaVersion == 0 {
		d.SchemaVersion = 1
	}
	if d.RackUnits <= 0 {
		d.RackUnits = 1
	}
	if d.AspectRatio <= 0 {
		d.AspectRatio = 8.5
	}
	if d.Model == "" {
		d.Model = d.ID
	}
	if d.Image.File != "" {
		// Prevent path traversal in image.file
		d.Image.File = filepath.Base(d.Image.File)
		if d.Image.File == "." || d.Image.File == ".." || d.Image.File == string(filepath.Separator) {
			d.Image.File = ""
		}
	}
	for i := range d.Ports {
		if d.Ports[i].X < 0 {
			d.Ports[i].X = 0
		} else if d.Ports[i].X > 1 {
			d.Ports[i].X = 1
		}
		if d.Ports[i].Y < 0 {
			d.Ports[i].Y = 0
		} else if d.Ports[i].Y > 1 {
			d.Ports[i].Y = 1
		}
	}
	return nil
}

// LoadDeviceCatalog loads embedded device definitions and merges user overrides from <dspath>/devices/*.json.
func LoadDeviceCatalog() {
	loaded := make(map[string]*DeviceCatalogEnt)

	// 1. Load embedded conf/devices/*.json
	entries, err := fs.ReadDir(conf, "conf/devices")
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
				continue
			}
			data, err := fs.ReadFile(conf, "conf/devices/"+entry.Name())
			if err != nil {
				log.Printf("LoadDeviceCatalog embedded read %s err=%v", entry.Name(), err)
				continue
			}
			defs, err := ParseDeviceDefsJSON(data)
			if err != nil {
				log.Printf("LoadDeviceCatalog embedded parse %s err=%v", entry.Name(), err)
				continue
			}
			for _, d := range defs {
				if err := ValidateDeviceDef(d); err != nil {
					log.Printf("LoadDeviceCatalog embedded validate %s err=%v", entry.Name(), err)
					continue
				}
				d.Source = "builtin"
				loaded[d.ID] = d
			}
		}
	} else {
		log.Printf("LoadDeviceCatalog read embedded dir err=%v", err)
	}

	// 2. Load user overrides from <dspath>/devices/*.json
	userDir := GetDeviceCatalogDir()
	if userDir != "" {
		if userEntries, err := os.ReadDir(userDir); err == nil {
			for _, entry := range userEntries {
				if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
					continue
				}
				fullPath := filepath.Join(userDir, entry.Name())
				data, err := os.ReadFile(fullPath)
				if err != nil {
					log.Printf("LoadDeviceCatalog user read %s err=%v", fullPath, err)
					continue
				}
				defs, err := ParseDeviceDefsJSON(data)
				if err != nil {
					log.Printf("LoadDeviceCatalog user parse %s err=%v", fullPath, err)
					continue
				}
				for _, d := range defs {
					if err := ValidateDeviceDef(d); err != nil {
						log.Printf("LoadDeviceCatalog user validate %s err=%v", fullPath, err)
						continue
					}
					d.Source = "user"
					loaded[d.ID] = d
				}
			}
		}
	}

	list := make([]*DeviceCatalogEnt, 0, len(loaded))
	for _, d := range loaded {
		d.HasImage = hasDeviceImage(d)
		list = append(list, d)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Source != list[j].Source {
			// Show user definitions first
			return list[i].Source == "user"
		}
		if list[i].Vendor != list[j].Vendor {
			return list[i].Vendor < list[j].Vendor
		}
		return list[i].Model < list[j].Model
	})

	deviceCatalogLock.Lock()
	deviceCatalogMap = loaded
	deviceCatalogList = list
	deviceCatalogLock.Unlock()
}

// ReloadDeviceCatalog refreshes the in-memory device catalog from embedded and user directories.
func ReloadDeviceCatalog() {
	LoadDeviceCatalog()
}

// GetDeviceCatalog returns a copy of all loaded device catalog entries.
func GetDeviceCatalog() []*DeviceCatalogEnt {
	deviceCatalogLock.RLock()
	if len(deviceCatalogList) == 0 {
		deviceCatalogLock.RUnlock()
		LoadDeviceCatalog()
		deviceCatalogLock.RLock()
	}
	defer deviceCatalogLock.RUnlock()

	ret := make([]*DeviceCatalogEnt, len(deviceCatalogList))
	for i, d := range deviceCatalogList {
		cp := *d
		cp.HasImage = hasDeviceImage(&cp)
		ret[i] = &cp
	}
	return ret
}

// GetDeviceModel returns a single device definition by ID, or nil if not found.
func GetDeviceModel(id string) *DeviceCatalogEnt {
	if id == "" {
		return nil
	}
	deviceCatalogLock.RLock()
	if len(deviceCatalogMap) == 0 {
		deviceCatalogLock.RUnlock()
		LoadDeviceCatalog()
		deviceCatalogLock.RLock()
	}
	d, ok := deviceCatalogMap[id]
	deviceCatalogLock.RUnlock()
	if !ok || d == nil {
		return nil
	}
	cp := *d
	cp.HasImage = hasDeviceImage(&cp)
	return &cp
}

func hasDeviceImage(d *DeviceCatalogEnt) bool {
	if d == nil || !IsValidDeviceID(d.ID) {
		return false
	}
	if p := FindUserDeviceImagePath(d.ID); p != "" {
		return true
	}
	if d.Image.File != "" {
		if _, err := fs.Stat(conf, "conf/devices/images/"+d.Image.File); err == nil {
			return true
		}
	}
	return false
}

// FindUserDeviceImagePath returns the path to a user-provided image for the given device ID, if present.
func FindUserDeviceImagePath(id string) string {
	if !IsValidDeviceID(id) {
		return ""
	}
	imgDir := GetDeviceImagesDir()
	if imgDir == "" {
		return ""
	}
	for _, ext := range deviceImageExts {
		p := filepath.Join(imgDir, id+ext)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

// ReadDeviceImage returns the raw image bytes and file extension (".png", ".svg", etc.) for a device ID.
// User images in <dspath>/devices/images/ take precedence over embedded images.
func ReadDeviceImage(id string) ([]byte, string, error) {
	if !IsValidDeviceID(id) {
		return nil, "", fmt.Errorf("invalid device id: %q", id)
	}
	if userPath := FindUserDeviceImagePath(id); userPath != "" {
		b, err := os.ReadFile(userPath)
		if err != nil {
			return nil, "", err
		}
		return b, strings.ToLower(filepath.Ext(userPath)), nil
	}
	d := GetDeviceModel(id)
	if d != nil && d.Image.File != "" {
		b, err := fs.ReadFile(conf, "conf/devices/images/"+d.Image.File)
		if err == nil {
			return b, strings.ToLower(filepath.Ext(d.Image.File)), nil
		}
	}
	return nil, "", os.ErrNotExist
}

// SaveUserDeviceDef saves a single device definition JSON into <dspath>/devices/<id>.json and reloads the catalog.
func SaveUserDeviceDef(d *DeviceCatalogEnt) error {
	if err := ValidateDeviceDef(d); err != nil {
		return err
	}
	dir := GetDeviceCatalogDir()
	if dir == "" {
		return ErrDBNotOpen
	}
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}
	toSave := *d
	toSave.Source = ""
	toSave.HasImage = false
	b, err := json.MarshalIndent(&toSave, "", "  ")
	if err != nil {
		return err
	}
	target := filepath.Join(dir, d.ID+".json")
	if err := os.WriteFile(target, b, 0600); err != nil {
		return err
	}
	ReloadDeviceCatalog()
	return nil
}

// DeleteUserDeviceImage removes any user-uploaded image for the given device ID.
func DeleteUserDeviceImage(id string) error {
	if !IsValidDeviceID(id) {
		return fmt.Errorf("invalid device id: %q", id)
	}
	imgDir := GetDeviceImagesDir()
	if imgDir == "" {
		return ErrDBNotOpen
	}
	for _, ext := range deviceImageExts {
		p := filepath.Join(imgDir, id+ext)
		if _, err := os.Stat(p); err == nil {
			if err := os.Remove(p); err != nil {
				return err
			}
		}
	}
	ReloadDeviceCatalog()
	return nil
}

// DeleteUserDeviceModel deletes a user-defined device JSON (<dspath>/devices/<id>.json)
// and any associated user image (<dspath>/devices/images/<id>.*), then reloads the catalog.
func DeleteUserDeviceModel(id string) error {
	if !IsValidDeviceID(id) {
		return fmt.Errorf("invalid device id: %q", id)
	}
	dir := GetDeviceCatalogDir()
	if dir == "" {
		return ErrDBNotOpen
	}
	defPath := filepath.Join(dir, id+".json")
	if _, err := os.Stat(defPath); err == nil {
		if err := os.Remove(defPath); err != nil {
			return err
		}
	}
	imgDir := GetDeviceImagesDir()
	if imgDir != "" {
		for _, ext := range deviceImageExts {
			p := filepath.Join(imgDir, id+ext)
			if _, err := os.Stat(p); err == nil {
				if err := os.Remove(p); err != nil {
					return err
				}
			}
		}
	}
	ReloadDeviceCatalog()
	return nil
}
