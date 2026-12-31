# Network Node Device Panel Catalog Guide

TWSNMP FK allows switching each network node on the map between **Standard Grid** mode and **Device Panel** mode.  
In addition to the built-in device catalog, users can add custom device definitions (JSON) and their own front-panel images (PNG / JPEG / WebP / SVG).

---

## 1. Directory Layout & Precedence

TWSNMP FK loads device definitions and images from two layers:

1. **Built-in Catalog**: Bundled with the application (Cisco IOSv / IOSvL2 / Catalyst, Arista vEOS-lab, Yamaha RTX / SWX, etc.).
2. **User Catalog**: Stored inside the datastore folder (`<dspath>`):
   - Device definitions: `<dspath>/devices/*.json`
   - Custom images: `<dspath>/devices/images/<id>.(png|jpg|jpeg|webp|svg)`

### Merge Rules
- If a user JSON defines the same `id` as a built-in entry, the **user definition overrides** the built-in entry.
- Placing `<dspath>/devices/images/<id>.png` (or using **Set image** in the UI) overrides only the visual image while keeping the port coordinates from the definition.
- When no image file is present, TWSNMP FK automatically renders a unified vector 1U chassis from `style` and `ports`.
- Logical or unmatched ports (such as `Po1`, `Port-Channel1`, subinterfaces, or alias-named ports) are automatically placed on an auxiliary port strip beneath the chassis so links and LEDs are never lost.

---

## 2. Using Device Panel Mode in the UI

1. Right-click a network node on the map and select **Edit**.
2. In **Map Display Settings**, change **Display mode** to **Device panel**.
3. Choose a model by clicking **Auto detect** or selecting from the **Device model** dropdown (leave empty for auto-detect / generic 1U fallback).
4. Optional user customization buttons:
   - **Import JSON**: Import a custom device definition JSON (single object or array).
   - **Set image**: Register a PNG / JPEG / WebP / SVG image for the selected device model (raster images wider than 1200px are automatically resized; SVGs are sanitized).
   - **Export JSON**: Export an existing definition as a template for editing.

---

## 3. Device Definition JSON Schema

```json
{
  "schemaVersion": 1,
  "id": "vendor-model-id",
  "vendor": "Cisco",
  "model": "Catalyst 9200L-24P-4G",
  "category": "switch",
  "rackUnits": 1,
  "aspectRatio": 9.8,
  "style": {
    "chassisColor": "#323842",
    "bezelColor": "#1d222a",
    "accentColor": "#38bdf8",
    "rackEars": true,
    "labelText": "C9200L-24P-4G"
  },
  "match": {
    "snmp": {
      "sysObjectIDs": [".1.3.6.1.4.1.9.1.2494"],
      "entPhysicalModelName": ["(?i)^C9200L-24P-4G"],
      "sysDescr": ["(?i)C9200L-24P-4G"],
      "minPorts": 0,
      "maxPorts": 0
    },
    "gnmi": {
      "partNo": ["(?i)^C9200L-24P-4G"]
    },
    "ssh": {
      "command": "show inventory",
      "pattern": "PID:\\s*C9200L-24P-4G"
    }
  },
  "image": {
    "file": ""
  },
  "ports": [
    {
      "id": "gi1/0/1",
      "label": "1",
      "aliases": ["GigabitEthernet1/0/1", "Gi1/0/1"],
      "type": "1000base-t",
      "x": 0.22,
      "y": 0.34,
      "row": "top",
      "coordinatesVerified": true
    }
  ]
}
```

---

## 4. Prompts for Generating Definitions with AI (Claude / ChatGPT / Gemini)

You can use multimodal AI apps (Claude Desktop, ChatGPT, Gemini, etc.) to generate TWSNMP FK device definition JSON files from downloaded front-panel images or hardware specs.

### Prompt A: Generate Definition JSON from a Downloaded Front-Panel Image

Attach a cropped front-panel image (PNG / JPEG / WebP) and paste the following prompt:

```text
You are an assistant creating a device definition JSON for the network monitoring app "TWSNMP FK".
Analyze the attached front-panel image of a network device and output a single valid TWSNMP FK device definition JSON.

## Device Info (fill in what you know)
- Vendor / Model: (e.g., Cisco Catalyst 9200L-24P-4G)
- SNMP ifName convention: (e.g., GigabitEthernet1/0/1..24, GigabitEthernet1/1/1..4)
- sysDescr or sysObjectID (optional): (leave empty arrays if unknown)

## Rules
1. Output valid JSON only so it can be saved directly as `<id>.json`.
2. `id` must match `^[a-z0-9][a-z0-9._-]{0,63}$` (lowercase letters, digits, hyphens).
3. Compute `aspectRatio` as `image_width / image_height` rounded to 2 decimal places.
4. Measure normalized center coordinates `(x, y)` in `[0.000, 1.000]` for every physical network port (top-left = `(0, 0)`, bottom-right = `(1, 1)`):
   - For two-row port blocks, set `row: "top"` and `row: "bottom"`.
   - Align vertical pairs to the same `x`, and align each row to the same `y`.
   - Preserve physical gaps between port groups (e.g., between RJ45 blocks and SFP uplinks).
5. Use standard port types such as `1000base-t`, `1000base-x-sfp`, `10gbase-x-sfpp`, `console`.
6. Include common SNMP `ifName` / `ifDescr` variants in `ports[].aliases`.
7. Self-check before outputting:
   - Total port count matches the image.
   - `x` increases monotonically from left to right.
   - All `x` and `y` values are within `0.0` to `1.0`.

## Target Schema
{
  "schemaVersion": 1,
  "id": "vendor-model",
  "vendor": "VendorName",
  "model": "ModelName",
  "category": "switch",
  "rackUnits": 1,
  "aspectRatio": 9.5,
  "style": {
    "chassisColor": "#2b3038",
    "bezelColor": "#1c2026",
    "accentColor": "#0ea5e9",
    "rackEars": true,
    "labelText": "ModelName"
  },
  "match": {
    "snmp": { "sysObjectIDs": [], "entPhysicalModelName": [], "sysDescr": [] },
    "gnmi": { "partNo": [] },
    "ssh": { "command": "", "pattern": "" }
  },
  "image": { "file": "" },
  "ports": [
    {
      "id": "gi1/0/1",
      "label": "1",
      "aliases": ["GigabitEthernet1/0/1", "Gi1/0/1"],
      "type": "1000base-t",
      "x": 0.220,
      "y": 0.340,
      "row": "top",
      "coordinatesVerified": false
    }
  ]
}
```

### Prompt B: Generate Parametric Vector Panel JSON from Hardware Specs (No Image)

```text
Create a valid TWSNMP FK device definition JSON (schemaVersion: 1) for the built-in vector chassis renderer based on these specs:

- Vendor / Model: (e.g., Juniper EX2300-24T)
- Form factor: (e.g., 1U rack-mount / desktop)
- Physical ports: (e.g., 24x 1G RJ45 in 2 rows x 12 cols + 4x 10G SFP+ on the right)
- SNMP port naming: (e.g., ge-0/0/0..ge-0/0/23, xe-0/1/0..xe-0/1/3)

Layout guidelines:
- Reserve x=0.04..0.18 on the left for status LEDs and model text label.
- Distribute physical ports cleanly within x=0.20..0.92.
- Use y=0.34 (row: "top") and y=0.70 (row: "bottom") for 2-row layouts, or y=0.56 (row: "bottom") for 1-row layouts.
- Do not reference vendor logos; keep `style.labelText` to a short plain model string.
Output valid JSON only.
```

### Prompt C: Fine-Tune Port Coordinates from a Map Screenshot

```text
When overlaying port LEDs on my device image in TWSNMP FK, the port positions are slightly misaligned.
Compare the attached screenshot with the JSON below and return the corrected full JSON with adjusted `ports[].x` and `ports[].y` values.

Observed offset (optional): (e.g., shifted slightly right overall, bottom row y is too high)

Current JSON:
(paste JSON here)
```
