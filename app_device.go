package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/twsnmp/twsnmpfk/backend"
	"github.com/twsnmp/twsnmpfk/datastore"
	"github.com/twsnmp/twsnmpfk/i18n"
	wails "github.com/wailsapp/wails/v2/pkg/runtime"
)

// DeviceImagePreviewResp holds the selected local image path and data URL for live preview before saving.
type DeviceImagePreviewResp struct {
	Path    string `json:"Path"`
	DataURL string `json:"DataURL"`
	Error   string `json:"Error,omitempty"`
}

// SaveUserDeviceModelResp holds the saved custom model ID or error message.
type SaveUserDeviceModelResp struct {
	ID    string `json:"ID"`
	Error string `json:"Error,omitempty"`
}

// GetDeviceCatalog returns all loaded device catalog entries (builtin + user custom).
func (a *App) GetDeviceCatalog() []*datastore.DeviceCatalogEnt {
	return datastore.GetDeviceCatalog()
}

// ReloadDeviceCatalog reloads builtin and user device definitions from disk.
func (a *App) ReloadDeviceCatalog() []*datastore.DeviceCatalogEnt {
	datastore.ReloadDeviceCatalog()
	return datastore.GetDeviceCatalog()
}

// GetDeviceImage returns the data: URL of a device's image, or "" if none is installed.
func (a *App) GetDeviceImage(id string) string {
	return backend.GetDeviceImageDataURL(id)
}

// DetectNetworkDeviceModel detects the best matching device catalog model for a network node.
func (a *App) DetectNetworkDeviceModel(id string) backend.DeviceMatchResult {
	n := datastore.GetNetwork(id)
	if n == nil {
		return backend.DeviceMatchResult{Error: "network not found"}
	}
	res := backend.DetectDeviceModelForNetwork(n)
	if res == nil {
		return backend.DeviceMatchResult{}
	}
	return *res
}

// SelectDeviceImageForPreview opens a file dialog to choose a local image and returns a preview data URL
// without persisting it until the user saves the custom device model.
func (a *App) SelectDeviceImageForPreview() DeviceImagePreviewResp {
	file, err := wails.OpenFileDialog(a.ctx, wails.OpenDialogOptions{
		Title: i18n.Trans("Select device image"),
		Filters: []wails.FileFilter{{
			DisplayName: "Image Files (*.png;*.jpg;*.jpeg;*.webp;*.svg)",
			Pattern:     "*.png;*.jpg;*.jpeg;*.webp;*.svg",
		}},
	})
	if err != nil {
		return DeviceImagePreviewResp{Error: err.Error()}
	}
	if file == "" {
		return DeviceImagePreviewResp{}
	}
	dataURL, err := backend.ReadImageFileAsDataURL(file)
	if err != nil {
		return DeviceImagePreviewResp{Error: err.Error()}
	}
	return DeviceImagePreviewResp{
		Path:    file,
		DataURL: dataURL,
	}
}

// SaveUserDeviceModel creates or updates a custom device model and optionally saves or removes its image.
func (a *App) SaveUserDeviceModel(def datastore.DeviceCatalogEnt, imageSrcPath string, removeImage bool) SaveUserDeviceModelResp {
	def.ID = strings.TrimSpace(def.ID)
	if def.ID == "" {
		def.ID = fmt.Sprintf("custom-%x", time.Now().UnixNano())
	}
	if err := datastore.SaveUserDeviceDef(&def); err != nil {
		return SaveUserDeviceModelResp{Error: err.Error()}
	}
	if removeImage {
		if err := datastore.DeleteUserDeviceImage(def.ID); err != nil {
			return SaveUserDeviceModelResp{ID: def.ID, Error: err.Error()}
		}
	}
	if imageSrcPath != "" {
		if err := backend.SaveUserDeviceImageFromFile(def.ID, imageSrcPath); err != nil {
			return SaveUserDeviceModelResp{ID: def.ID, Error: err.Error()}
		}
	}
	return SaveUserDeviceModelResp{ID: def.ID}
}

// DeleteUserDeviceModel removes a custom device model definition and its associated image file.
func (a *App) DeleteUserDeviceModel(id string) string {
	if err := datastore.DeleteUserDeviceModel(id); err != nil {
		return err.Error()
	}
	return ""
}
