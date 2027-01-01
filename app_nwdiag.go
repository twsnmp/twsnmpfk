package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/twsnmp/twsnmpfk/backend"
	"github.com/twsnmp/twsnmpfk/i18n"
	wails "github.com/wailsapp/wails/v2/pkg/runtime"
)

// GetNwdiagData builds the nwdiag subnet model and PlantUML source from current datastore data.
func (a *App) GetNwdiagData(opts backend.NwdiagOptions) *backend.NwdiagModel {
	return backend.BuildNwdiagModel(opts)
}

// RenderNwdiagPlantUML re-renders PlantUML syntax from a user-customized NwdiagModel.
func (a *App) RenderNwdiagPlantUML(model backend.NwdiagModel) string {
	return backend.RenderNwdiagPlantUML(&model)
}

// ExportNwdiagPlantUML saves PlantUML nwdiag text to a .puml file via native SaveFileDialog.
func (a *App) ExportNwdiagPlantUML(content string) (string, error) {
	ts := time.Now().Format("20060102150405")
	selectedFile, err := wails.SaveFileDialog(a.ctx, wails.SaveDialogOptions{
		Title:           i18n.Trans("Export PlantUML"),
		DefaultFilename: "TWSNMPFK_NWDIAG_" + ts + ".puml",
		Filters: []wails.FileFilter{{
			DisplayName: "PlantUML Diagram (*.puml)",
			Pattern:     "*.puml",
		}},
		CanCreateDirectories: true,
	})
	if err != nil {
		return "", err
	}
	if selectedFile == "" {
		return "", nil
	}
	if err := os.WriteFile(selectedFile, []byte(content), 0600); err != nil {
		return "", err
	}
	return selectedFile, nil
}

// ExportNwdiagSVG saves the rendered nwdiag SVG markup to a .svg file.
func (a *App) ExportNwdiagSVG(svgContent string) (string, error) {
	ts := time.Now().Format("20060102150405")
	selectedFile, err := wails.SaveFileDialog(a.ctx, wails.SaveDialogOptions{
		Title:           i18n.Trans("Export SVG"),
		DefaultFilename: "TWSNMPFK_NWDIAG_" + ts + ".svg",
		Filters: []wails.FileFilter{{
			DisplayName: "SVG Vector Graphic (*.svg)",
			Pattern:     "*.svg",
		}},
		CanCreateDirectories: true,
	})
	if err != nil {
		return "", err
	}
	if selectedFile == "" {
		return "", nil
	}
	if err := os.WriteFile(selectedFile, []byte(svgContent), 0600); err != nil {
		return "", err
	}
	return selectedFile, nil
}

// ExportNwdiagPNG saves a base64-encoded PNG of the nwdiag diagram to a .png file.
func (a *App) ExportNwdiagPNG(pngBase64 string) (string, error) {
	if pngBase64 == "" {
		return "", fmt.Errorf("no PNG data provided")
	}
	parts := strings.SplitN(pngBase64, ",", 2)
	b64 := parts[0]
	if len(parts) > 1 {
		b64 = parts[1]
	}
	pngBytes, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64 PNG: %w", err)
	}
	ts := time.Now().Format("20060102150405")
	selectedFile, err := wails.SaveFileDialog(a.ctx, wails.SaveDialogOptions{
		Title:           i18n.Trans("Export PNG"),
		DefaultFilename: "TWSNMPFK_NWDIAG_" + ts + ".png",
		Filters: []wails.FileFilter{{
			DisplayName: "PNG Image (*.png)",
			Pattern:     "*.png",
		}},
		CanCreateDirectories: true,
	})
	if err != nil {
		return "", err
	}
	if selectedFile == "" {
		return "", nil
	}
	if err := os.WriteFile(selectedFile, pngBytes, 0600); err != nil {
		return "", err
	}
	return selectedFile, nil
}
