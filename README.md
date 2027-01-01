# TWSNMP FK

[日本語版はこちら](README_ja.md)

[![Go Report Card](https://goreportcard.com/badge/github.com/twsnmp/twsnmpfk)](https://goreportcard.com/report/github.com/twsnmp/twsnmpfk)
![GitHub Go version](https://img.shields.io/github/go-mod/go-version/twsnmp/twsnmpfk)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/twsnmp/twsnmpfk)
![GitHub License](https://img.shields.io/github/license/twsnmp/twsnmpfk)
![GitHub Repo stars](https://img.shields.io/github/stars/twsnmp/twsnmpfk?style=social)
【Built with】
![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=for-the-badge&logo=go&logoColor=white)
![Wails](https://img.shields.io/badge/wails-%23E24329.svg?style=for-the-badge&logo=wails&logoColor=white)
![Svelte](https://img.shields.io/badge/svelte-%23f1413d.svg?style=for-the-badge&logo=svelte&logoColor=white)

TWSNMP FK is a next-generation Network Management System. It combines the performance of Go, the simplicity of Svelte, and the seamless desktop experience of Wails to provide a lightweight yet powerful observability tool.

![TWSNMP FK](docs/images/en/readme_hero_banner.png)

---

Ultra lightweight SNMP manager.
To keep maps and event logs, etc. always visible.
It is designed to be used in Windows kiosk mode.
Of course, it can also be used as a normal application.

![](doc/images/en/readme_overview_map.png)

## Document

[English](https://twsnmp.github.io/twsnmpfk/index.html)

## Status

The following functions will work

- Network map
- Node list
- Polling (PING/TCP/HTTP/NTP/DNS/SNMP/gNMI/STUN)
- Event log
- Syslog reception
- SNMP TRAP reception
- ARP monitoring
- MIB browser
- PING Confirmation
- Panel Display
- Host resource MIB display
- Wake On LAN support
- HTML e-mail notification, periodic report
- Anomaly Detection
- NetFlow/IPFIX
- sFlow
- gNMI
- PKI (CA and CRL/OCSP/ACME/SCEP server)
- SSH Server
- TCP Log server
- OpenTelemetry collector
- MCP Server
- MQTT Server and Polling
- STUN global IP inspection and monitoring

## Build 

The following environment is used for development

 - go 1.24 or higher
 - wails 2.9.3 or higher
 - nsis
 - go-task

You can build it with the following command.

 ````
 task
 ````

## Run

Double-click from the built executable file to drive it as a normal application.

### Special Notes for Linux Environments

In Linux environments, running the application as a normal user will result in permission errors during startup (e.g., `socket: operation not permitted` when setting up ICMP Ping, or errors when binding to privileged ports under 1024 like 514 for Syslog or 162 for Trap).

To resolve this securely, **do not run the application directly with `sudo`** (which will break connection to the X11/Wayland display server, preventing the GUI from launching). Instead, grant the executable the required Capabilities to bind to privileged ports and use raw sockets, and then run it as a normal user.

Additionally, modern Linux distributions (like Ubuntu) do not have the `arp` command installed by default. **You must install the `net-tools` package to use the ARP monitoring feature.**

1. **Grant Capabilities**:
   ```bash
   sudo setcap 'cap_net_bind_service,cap_net_raw+ep' ./twsnmpfk
   ```
2. **Install ARP Monitoring Tools (net-tools)**:
   ```bash
   sudo apt-get update && sudo apt-get install -y net-tools
   ```
3. **Run as a normal user**:
   ```bash
   ./twsnmpfk
   ```

This allows the application to perform ping monitoring, ARP monitoring, and receive syslog/traps while properly displaying the GUI interface under your user session.

It can also be started from the command line by specifying the following parameters:

```
Usage of twsnmpfk:
 -caCert string
    	CA Cert path
  -clientCert string
    	Client cert path
  -clientKey string
    	Client key path
  -datastore string
    	Path to data store directory
  -kiosk
    	Kisok mode(frameless and full screen)
  -lang string
    	Language(en|jp)
  -lock string
    	Disable edit map and lock page(map or loc)
  -maxDispLog int
    	Max log size to diplay (default 10000)
  -mcpCert string
    	MCP server cert path
  -mcpKey string
    	MCP server key path
  -mqttCert string
    	MQTT server cert path
  -mqttFrom string
    	MQTT client IP
  -mqttKey string
    	MQTT server key path
  -mqttTCPPort int
    	MQTT server TCP port (default 1883)
  -mqttUsers string
    	MQTT user and password
  -mqttWSPort int
    	MQTT server WebSock port (default 1884)
  -netflowPort int
    	Netflow port (default 2055)
  -notifyOAuth2Port int
    	OAuth2 redirect port (default 8180)
  -otelCA string
    	OpenTelementry CA cert path
  -otelCert string
    	OpenTelemetry server cert path
  -otelGRPCPort int
    	OpenTelemetry server gRPC port (default 4317)
  -otelHTTPPort int
    	OpenTelemetry server HTTP port (default 4318)
  -otelKey string
    	OpenTelemetry server key path
  -ping string
    	ping mode icmp or udp
  -sFlowPort int
    	sFlow port (default 6343)
  -sshdPort int
    	SSH server port (default 2022)
  -syslogPort int
    	Syslog port (default 514)
  -tcpdPort int
    	tcp server port (default 8086)
  -trapPort int
    	SNMP TRAP port (default 162)
```

---

| Parameters | Description |
| --- | --- |
| dataStore | Datstore Pass |
| kiosk | Kiosk mode (frameless, full screen) |
| lock <page> | disable edit map and show fixed page |
| Maxdisplog <number> | Maximum number of logs (default 10000) |
| ping <Mode> | Ping operation mode (ICMP or UDP) |
| syslogPort <PORT> | Syslog receiving port (default 514) |
| trapPort <Port> | SNMP TRAP Reception port (Default 162) |
| sshdPort <Port> | SSH server port (Default 162) |
| sshdPort <port> | SSH Server Receive Port (Default 2022)|
| netflowPort <port> | NetFlow/IPFIX receive port (default 2055)|
| sFlowPort <port> | sFlow receiving port (default 6343)|
| tcpdPort <port> | TCP log receiving port (default 8086)|
| otelCA |OpenTelementry CA cert path|
| otelCert |OpenTelemetry server cert path|
| otelGRPCPort |OpenTelemetry server gRPC port (default 4317)|
| otelHTTPPort |OpenTelemetry server HTTP port (default 4318)|
| otelKey |OpenTelemetry server key path|
| mqttTCPPort |MQTT server TCP port (default 1883)|
| mqttWSPort |MQTT server Websock port (default 1884)|
| mqttCert |MQTT server cert path|
| mqttKey |MQTT server key path|
| mqttFrom |MQTT server Client|
| mqttUsers |MQTT server User ID and password list|
| mcpCert |MCP server cert path|
| mcpKey |MCP server key path|
| notifyOAuth2Port |OAuth2 redirect port (default 8180)|

## History

### v2.11.0

#### nwdiag Network Diagram Report & PlantUML Export
* **Network Diagram Report (`nwdiag`)**: Added a new **Network Diagram** tab to Comprehensive Report that automatically generates horizontal-bus IPv4 subnet diagrams (SVG) from map nodes, networks, lines, ARP tables, and VLAN data.
* **Interactive Controls & Subnet Customization**: Includes **Diagram**, **PlantUML**, and **Subnet Settings** sub-tabs with aggregation prefix selection, VLAN grouping, line-based bridge inference, ARP host inclusion, leaf range collapsing, short IP notation, state indicators, and per-subnet name/color/order customization.
* **PlantUML Export**: Added one-click PlantUML (`nwdiag`) copy and `.puml` download in the report, plus **PlantUML (nwdiag)** export in the Map Export dialog.

#### Device Panel View Mode & 38 Built-in / Custom Device Models
* **Device Panel Display Mode**: Network nodes can switch between **Standard grid** and **Device panel** mode to render chassis / custom device images with live port LEDs and connected link lines directly on the map.
* **38 Built-in Models across 12 Vendors**: Bundled built-in panel definitions for 38 major network devices (Yamaha, Cisco, Allied Telesis, Aruba, Buffalo, Fortinet, Juniper, MikroTik, NEC, TP-Link, Ubiquiti, Arista) with SNMP (`sysDescr` / `ENTITY-MIB`) auto-detection.
* **Custom Device Management & Port Calibration**: Added **Settings → Device Panel** and Network Editor support to register custom device models (PNG/JPEG/WebP/SVG images, SNMP match rules, JSON import/export) and an interactive **Port Coordinate Calibration** modal with drag positioning and 2-point grid alignment.

#### Topology Discovery, Auto Connect & Auto Layout Enhancements
* **Seed Recursive Discovery & Progress Improvements**: Added **Seed Recursive Discovery** (seed IPs, max hops, max nodes, allowed CIDRs, mDNS/SSDP/Traceroute supplement) alongside IP Range Scan, with phased execution progress and improved stop responsiveness.
* **Auto Connect & Speculative Line Approval**: Added **Auto Connect** (Strict: LLDP/CDP/gNMI/SSH; Speculative: including FDB/Traceroute/AI) to the map context menu, and **Approve / Reject Speculative Line** actions to the line context menu.
* **Auto Layout & Position Lock**: Improved line-crossing minimization, added **VLAN/Subnet Cluster** layout mode, and added **Lock / Unlock Position** to node and network context menus.
* **gNMI / SSH Topology Collection & Diagnostics**: Added gNMI/SSH neighbor discovery for regular nodes, **gNMI Tool** launch from the network node context menu, and phased progress with auth/connection/timeout/host-key diagnostic hints in Find Connection.

#### Independent SNMP/SSH/gNMI Settings, Bulk Clear & Fixes
* **Independent Protocol Settings**: Added independent ON/OFF toggles and separate credentials/ports for **SNMP**, **SSH**, and **gNMI** in Node Editor and Network Editor.
* **Clear All Map Elements (Testing)**: Added a confirmation-gated (`CLEAR MAP`) bulk-clear action for map elements under Map Settings → Advanced Operations while preserving map configuration, PKI, notifications, and logs.
* **Bug Fixes & Security Updates**: Separated periodic DNS resolution for fixed-hostname nodes from ARP watch, added SMTP HELO/Message-ID fallback for non-ASCII hostnames, fixed first-time SSH key save overwriting/ghost node creation and off-canvas dragging, and updated `brotli` (v1.2.7, GHSA-c9gr-gmg4-2vqv), `vite`, and `postcss-selector-parser`.

### v2.10.0

#### Map Line Display, Formatting & Interaction Enhancements
* **Separated Polling Measurement & Static Info**: `Polling for information` no longer overwrites static `Information`; when both are configured, the line displays `measurement (info)`.
* **Traffic Rate (`bps`) & Measurement Formatting**: Formats line traffic (`bps`/`obps` and SNMP `ps` mode octets) in **bits/sec** (`bps`, `Kbps`, `Mbps`, `Gbps`) with bidirectional `↓rx / ↑tx` display and combined RX + TX line width scaling, plus PING RTT/loss and count formatting.
* **Line Context Menu, Hover Tooltip & Editor Improvements**: Added right-click **Line Menu** (`Edit Line`, `Node 1/2 Polling Detail`, `Info Polling Detail`, `Correlation Analysis`, `Disconnect Line`), line hover tooltips, double-click to edit, `[Node Name]`-prefixed polling options, **Map Display Preview**, and inline disconnect confirmation.

#### UI & MIB Improvements
* **Fixed Modal Heights & Layout Optimization**: Standardized modal heights and layouts across dialogs and report screens to prevent vertical size jumping when content changes dynamically.
* **Cisco EnvMon MIB Fix**: Fixed Cisco EnvMon MIB OIDs in `mib.txt`.

### v2.9.0

#### TLS Post-Quantum Cryptography (PQC) Readiness Monitoring
* **New `pqc` Mode for `tls` Polling**: Added `pqc` mode and the **TLS PQC readiness check** template to verify PQC key exchange (`kex`), full PQC readiness including ML-DSA certificates (`full`), or specific algorithms such as `X25519MLKEM768` / `SecP256r1MLKEM768`.
* **Certificate Monitor & MCP Tool Enhancements**: Added a **PQC** status badge column (`full`, `kex`, `cert`, `none`) and expandable TLS details (TLS Version, Key Exchange, Signature Algorithm, PQC Readiness) to Server Certificate Monitor, and exposed these fields in `get_server_certificate_list`.

#### SSH Config Backup, Batch Command Execution & Ed25519
* **SSH Config / Batch Execution Modal**: Added **SSH Config/Exec** to Node List for multi-node configuration backup (with change detection and history comparison) and batch command execution with built-in presets for Cisco, Yamaha, OpenWrt, and Linux.
* **Ed25519 SSH Key Generation**: Switched generated SSH keys from RSA 4096 to Ed25519 and improved the SSH public key modal layout.

#### NetJSON Export, GIS Map Links, Polling Tolerance & MIB Templates
* **NetJSON (OpenWISP) Export**: Added standard NetJSON `NetworkGraph` format to Map Export.
* **GIS Map Link Rendering**: Added a **Show Links** toggle to the Location (GIS) map to visualize network links between nodes.
* **Polling Fail/Repair Tolerance**: Added `FailTolerance` and `RepairTolerance` (seconds) to polling settings to prevent flapping alerts on transient state changes.
* **Cisco Wi-Fi & Mobile MIB Templates**: Added MIB definitions and polling templates for Cisco WLC Wi-Fi client overload/zero-client detection, Cisco internal temperature, and LTE/5G cellular RSSI monitoring.

#### Embedded Local AI (tensai) & Security Updates
* **PLaMo 3 & YaRN RoPE Support**: Updated `github.com/mattn/tensai` to v0.0.37, adding support for PLaMo 3, YaRN RoPE context scaling, and model-specific prompt formatting (PLaMo 3, Gemma, Llama, ChatML).
* **Security Updates**: Updated `dompurify` and OpenTelemetry Collector dependencies.

### v2.8.0

#### Global Environmental, Disaster & Space Weather Monitoring (`env` Polling)
* **New `env` Polling Type**: Added dedicated open-API polling for `weather` (Open-Meteo temperature, humidity, pressure, 3h pressure diff, CAPE, wind), `quake` (P2PQuake / JMA / USGS earthquakes), `liden` (JMA LIDEN / Open-Meteo lightning strikes), and `space` (NOAA SWPC GOES X-ray solar flares and Planetary Kp-index).
* **Shared Caching & Coordinate Auto-Resolution**: Implemented `singleflight` request deduplication, per-source TTL caching, stale-if-error fallback, and automatic `lat`/`lon` resolution from node location, GeoIP, or map center.
* **Earth & Disaster Report & Map Integration**: Added the **Earth & Disaster** sub-tab with KPI summary cards to the Environmental Sensors report (`EnvSensor`), plus new formatting presets for map Drawing Items (`DrawItem`).

#### Polling Correlation Analysis (Statistics & tensai ML)
* **Cross-Node & Same-Node Correlation**: Added correlation discovery (all-vs-all and 1-vs-N) and detailed pair analysis across polling log time-series.
* **Algorithms**: Supports **Pearson**, **Spearman**, **Kendall**, **Cross-Correlation** (lag), **Distance Correlation**, and tensai ML algorithms (**Neural MLP**, **LSTM**, **kNN Regime**).
* **Report Tab, Polling List Modal & MCP Tools**: Added the **Correlation Analysis** tab in Report (with batch log loading optimization, progress/cancel, correlation network, time-series, scatter, lag profile, and variable matrix charts), **Find Correlation** / **Correlation** buttons in Polling List, and new MCP tools (`analyze_polling_correlation`, `discover_polling_correlations`).

#### Reliability, Performance, LLM & Security Improvements
* **Long-Running UI Leak & Latency Fixes**: Fixed UI responsiveness degradation and memory leaks during long-running sessions across map, logs, drawing items, and event log reports.
* **Node Downtime SLA Fixes**: Fixed polling grouping, ongoing incident status handling, and layout in Node Report Downtime & SLA.
* **Direct Gemini REST API Client & Retry Logic**: Replaced `langchaingo` googleai with a direct Gemini REST API client and added retry logic for transient LLM errors in Gemini calls and periodic reports.
* **Security Fixes**: Addressed CodeQL and Dependabot alerts.

### v2.7.0

#### OpenTelemetry (APM) Telemetry Polling
* **New `otel` Polling Type**: Added support for polling and alerting directly on received OpenTelemetry telemetry (metrics, trace spans, heartbeats) with automatic node state and event log integration.
  * `metric` mode: Monitor application metrics (Gauge, Sum, Count, Min, Max) and elapsed time against thresholds.
  * `trace` mode: Monitor error rate (%), average duration, and P95 duration per service/span, detecting span errors.
  * `heartbeat` mode: Detect telemetry reception stoppage/timeout from microservices and OTel agents.
* **UI Guides & Preset Modes**: Added OpenTelemetry option in polling settings dialog with full input guides and script examples. Also added a **direct "Add Polling" action button in the OpenTelemetry screen**, allowing users to select any metric (or trace) row and create a pre-populated polling item with one click (similar to Syslog/Trap views).

#### AI / LLM Operational Monitoring
* **LLM Modes for HTTP Polling**: Added `llm/openai` (OpenAI/vLLM `/v1/models`) and `llm/ollama` (Ollama `/api/tags`) modes to HTTP polling, supporting API authentication, available model counts, and latency (`rtt_ms`) health checks.

#### System Screen Overhaul & Receiver Port Monitoring
* **Status & Resource Monitor Tabs**: Split the System screen into **Status** (daemon health, version, clock, CPU/Memory/Disk KPIs, and receiver status) and **Resource Monitor** (chronological resource charts and history table) tabs.
* **Receiver Status & Port Conflict Detection**: Added live operational status monitoring (`running`, `stopped`, `error`) and port conflict error detection for built-in receiver servers (Syslog, SNMP Trap, NetFlow, sFlow, MQTT, OpenTelemetry gRPC/HTTP, ARP Watch, SSH, TCP).

#### Unified KPI Summary Cards & Report Summary Tables
* **List View KPI Cards**: Added unified KPI summary cards at the top of the **Node List**, **Polling List**, and **Address List** screens for instant visibility into operational health and counts.
* **Report Summary Cards & Tables**: Added KPI summary cards and aggregation tables to graph-based report screens (**Syslog**, **SNMP Trap**, **NetFlow**, **sFlow**, **sFlow Counter**, **ARP**, **MQTT**, and **AI**).

#### MCP Server Tool & Prompt Expansion
* **Expanded Tools & Prompts**: Added CRUD and analytics MCP tools along with extended MCP prompt templates for AI-driven network operations:
  * `get_otel_metrics`: Retrieve OTel metrics and latest data points.
  * `get_otel_traces`: Retrieve OTel trace summaries and error traces.
  * `get_sensor_list`: Retrieve connected sensor status (Wi-Fi, BLE, PCAP, WinLog, twagentneo).
  * `get_report_summary`: Retrieve summary data for report kinds (Wi-Fi APs, BLE devices, environmental sensors, DNS queries, Windows events, twagent threats, etc.).
  * Additional node/polling/line/network CRUD and analytics tools with updated MCP documentation.

#### Performance, Reliability & Security Fixes
* **Streaming Parquet Migration**: Converted log storage Parquet migration to streaming processing to eliminate freezes and out-of-memory (OOM) errors on large databases.
* **LLM Timeout & Log Sorting**: Extended periodic report AI summary timeout, added log limit sorting, and adjusted topology inference timeout.
* **UI / i18n & Table Fixes**:
  * Fixed the top navbar language toggle button to display the current language (`JA` / `EN`).
  * Fixed DataTable column headers, i18n labels, and charts across list, resource monitor, and report views to update reactively on language switching, and prevented undefined table access during DataTable re-initialization.
  * Kept the `Last Seen` column on a single line in the Windows Events report (`WinLogReport`) process tab.
* **Security Update**: Upgraded `excelize` to v2.11.1 to resolve GHSA-fq3v-74gv-27gm (CVE-2026-107223).

### v2.6.0

#### Comprehensive Report Suite & Sensor Monitoring (Ported from TWSNMP NEO)
* **Integrated Report View (Report)**: Ported the comprehensive report engine and data models (`logreport` package) from TWSNMP NEO, adding a new "Report" item to the top navigation. Aggregates, visualizes, and analyzes data collected from diverse sensors and endpoint agents across dedicated tabs.
* **Sensor Collection & Health Monitoring (Sensors Tab)**: Supports health state tracking, sensor types, sent/received message statistics, and last seen timestamps for external sensors including `twWifiScan`, `twBlueScan`, `twpcap`, `twwinlog`, and `twagentneo`. Includes telemetry and resource monitor modals, with full i18n support for sensor state change event logs.
* **Wi-Fi AP Report (Wi-Fi AP Tab)**: Displays detected Wi-Fi access points (SSID, BSSID, RSSI, channel, vendor) and channel distribution charts.
* **Bluetooth Report (Bluetooth (BLE) Tab)**: Displays BLE beacon/device discovery lists, vendor share pie charts, and RSSI signal strength distribution graphs.
* **Environmental Sensors Report (Environmental Sensors Tab)**: Aggregates and charts readings from SwitchBot and other environmental sensors (temperature, humidity, pressure, CO2), smart power plugs, and motion sensors.
* **Pcap Packet Analysis Report (Pcap Packet Analysis Tab)**: Analyzes packet captures from twpcap, providing breakdown statistics for EtherTypes, DNS queries and responses (with cached reverse lookup), RADIUS authentication flows, and TLS encrypted session flows.
* **Windows Events Report (Windows Events Tab)**: Aggregates and audits Windows security event logs (Event ID, logon/logoff, account management, Kerberos authentication) from twwinlog, featuring KPI cards and detailed event modals.
* **twagentneo Agent Report (twagentneo Tab)**: Monitors operational status, system resources, AI threat detection (via tensai), File Integrity Monitoring (FIM), Security Configuration Assessment (SCA), and process TCP communication flows from twagentneo agents.
* **ECharts Lifecycle & Data Export**: Integrated `echartAction` for reliable ECharts lifecycle cleanup and automatic dark mode adaptation. Added CSV and Excel (.xlsx) export capabilities across all report tabs.

#### In-App GUI Language Switching (Japanese / English)
* **Instant Reactive Switching**: Added language switching buttons to the Top navigation bar, Welcome screen, and Map Config dialog. Instantly toggles between Japanese and English across all UI components without requiring application restarts or reloads.
* **Persistence & CLI Priority**: Persists the selected language in local storage and the map database (bbolt config bucket). The `-lang` command-line flag takes highest priority when specified, falling back to the OS locale if omitted.
* **Comprehensive Multi-Language Coverage**: Expanded multi-language (i18n) localization to newly added report screens and OpenTelemetry tables and DataTables.

#### OpenTelemetry (OTel) Trace Time Range & UI Enhancements
* **Presets & Time Range Modal**: Added quick time range presets (e.g. 1h, 6h, 24h) and an interactive custom date/time range modal to the OTel Trace screen.
* **Chart-Linked Filtering**: Supports interactive time range filtering synchronized with the trace latency time-series chart.

#### Node Memo Appearance Images
* **Device Appearance Photos**: Added the ability to register and preview photos and appearance images in node memos, enabling fast physical device identification directly from node reports.

#### Map & Drawing Item Improvements & Stability
* **Background Image Dialog Enhancements**: Added aspect ratio locking, size presets, and live placement preview.
* **Drawing Item Fixes**: Resolved an issue where previously added images reappeared when creating new drawing items, fixed gauge title visibility bugs, and improved editor preview consistency.
* **Freeze Prevention & Update Throttling**: Eliminated screen freezing during map interactions and properly throttled/paused periodic map refreshes while dialogs are open.
* **Availability & SLA Display**: Improved Node Report SLA/Availability tab to display pollings without failure history and resolved overlapping text on SLA target lines.

#### UI Standardization & Polish
* **Standardized Dialogs & Input Heights**: Widened configuration dialogs and unified input/select heights (`h-9 text-xs`) for enhanced readability and ease of use.
* **Log Search Dialog Overhaul**: Widened the modal, unified control heights, prevented window resizing glitches, and added quick time range buttons.
* **Table Layout Polish**: Optimized Syslog Normalized Analysis table with text wrapping to eliminate horizontal scrolling, and adjusted Node Report tab styling to fit neatly on a single line.

#### Documentation & Screenshot Refresh
* **Updated Screenshots**: Refreshed major screenshots throughout documentation to the latest dark mode UI.
* **Expanded Documentation**: Significantly expanded documentation for the Comprehensive Report (all 7 tabs), Network Report (including FDB tables), OpenTelemetry (traces and DAG graphs), and Discovery progress screens.

#### Security, Upgrades & Bug Fixes
* **Server Port Release**: Fixed an issue where the port was not properly released upon stopping the ACME server.
* **PKI Fix**: Corrected Base64 encoding in EST certificate response handling (`sendESTPKCS7Response`).
* **Accessibility (a11y) Fixes**: Resolved accessibility warnings on node image previews and MIB browser tables.
* **Dependency Upgrades**: Upgraded Wails to v2.17.1, gosnmp to v1.47.0, Echo to v4.16.1, go-jose to v4.1.6, vite, and dompurify to address known vulnerabilities.

### v2.5.0

#### Major PKI Enhancements (EST RFC 7030 & ACME Improvements)
* **Integrated EST (RFC 7030) Server**: When the ACME server is enabled, RFC 7030 compliant EST (Enrollment over Secure Transport) services are automatically provided over the same HTTPS port. Supports root CA certificate retrieval (`/.well-known/est/cacerts`), CSR enrollment (`simpleenroll`), and renewal (`simplereenroll`) on standard and labeled endpoints.
* **mTLS / HTTP Basic Authentication & Node Matching**: EST requires either mTLS with a valid client certificate issued by this CA or HTTP Basic Authentication using the node's password/username. Strictly verifies that CSR SANs (DNS, IP, RFC 4043 PermanentIdentifier), Subject CN, or client IP match a registered node on the map.
* **Extended ACME Challenge Support**: Added support for `DNS-01` challenges (including wildcard `*.example.com` certificates and base-domain node matching) and `IP-01` challenges (RFC 8738 for IPv4/IPv6 via `http-01` and `tls-alpn-01`).
* **Device Attestation**: Supports hardware device attestation for Apple Managed Device Attestation (`apple`, iOS 16 / iPadOS 16 / macOS 14+) and YubiKey PIV / Smallstep (`step`). Embeds RFC 4043 `PermanentIdentifier` (OID `1.3.6.1.5.5.7.8.3`) in certificate SANs to correlate with node serial numbers or UDIDs.

#### Local LLM (tensai v0.0.35) Stability & Expanded Preset Models
* **Updated Engine & Optimization**: Upgraded `tensai` to v0.0.35 with automatic detection and optimization for ARM64 NEON SIMD environments.
* **Expanded Preset Models**: Added high-efficiency, lightweight models to the Model Manager presets, including Qwen2.5, Qwen3, LLM-jp, Gemma, SmolLM, and Phi.
* **Robust Inference & UI Polish**: Fixed type assertions in GGUF tokenizer creation to ensure stable inference, removed pseudo-fallback responses in favor of accurate error reporting, and switched model deletion to an inline confirmation UI.

#### Revamped IP Address Management (IPAM) Report
* **Subnet Relative Density Heatmap**: Introduced a 100-bucket normalized utilization density heatmap (0%–100%) to provide a rapid, lightweight visual overview across large and enterprise-scale networks.
* **Hierarchical Drill-Down**: In wide address spaces, aggregates utilization into /24 subnet blocks and allows users to click and drill down into individual host assignments (1–254).
* **Subnet Range Table & Inline Search**: Lists all managed subnet ranges with Start/End IP, pool size, used count, and usage rate. Added real-time search and highlighting by hostname, IP address, or MAC address.

#### Polling Editor Improvements
* **Dynamic Mode Selection**: Automatically presents an interactive dropdown of available modes when selecting a monitoring type (supports PING, SNMP, HTTP, TCP, TLS, DNS, SSH, gRPC, Syslog, NTP, STUN, etc.).
* **Dynamic Parameter & Script Guidance**: Contextually displays input placeholders, configuration hints, and usable script evaluation variables based on the selected type and mode.

#### MIB Browser / Tree & gNMI Tool Usability
* **Improved MIB Tree Usability**: Supports single-click selection to apply OIDs immediately, preserves tree expansion state, and shows MIB object descriptions on hover via tooltips.
* **Keyboard Shortcuts**: Added `Cmd/Ctrl + Enter` shortcuts in MIB Browser and gNMI Tool to quickly trigger data retrieval, and `Esc` to close.
* **gNMI Tool Optimization**: Optimized layout responsiveness and unified multi-language (i18n) terminology.

#### macOS Tahoe / WebKit Deadlock Resolution & Stability
* **macOS Tahoe WebKit Deadlock Fix**: Replaced native WebView reload with content layer reload (`window.location.reload()`) to prevent deadlock in macOS Tahoe's WebKit/CVDisplayLink, eliminated periodic reloads, and strengthened the map polling loop.
* **Performance Enhancements**: Optimized log store format checks on settings dialog open by skipping unnecessary bbolt scans, eliminating UI opening delays. Fixed an unresponsive issue when opening the OpenTelemetry log tab.
* **Security & Vulnerability Fixes**: Resolved CVE vulnerabilities across dependencies including excelize, postcss-selector-parser, devalue, dompurify, and opentelemetry.

### v2.4.0

#### Threat Detection & Compliance Auditing with Sigma Rules
* **Sigma Rule Engine Integration**: Natively integrated the open-standard Sigma rule engine for log threat detection. Comes with 75 embedded rule packs covering Linux authentication/system security, network threats, Windows AD/client attacks, web application attacks, and Wazuh compliance auditing.
* **Syslog Report Sigma Analysis**: Added a "Sigma Detection" tab to the Syslog Report. Visualizes findings with severity breakdowns (Critical, High, Medium, Low), top detected rules and tags, and timeline trends. Includes a detailed rule detection table and AI (LLM) explanation for threat triage and remediation guidance.
* **Sigma Polling & Custom Rules**: Added a `sigma` mode to `log` polling along with a predefined "Syslog Threat Detection (Sigma)" template to monitor incoming log streams in real-time. Supports auto-loading custom Sigma rules placed in the data folder (`datastore/sigma`).

#### Embedded Local LLM with tensai & WebGPU Management
* **Native Local LLM Execution**: Integrated the `tensai` local LLM engine, enabling AI-assisted diagnostics and explanations entirely offline without external cloud APIs (OpenAI, Anthropic, Gemini) or separate server daemons (Ollama).
* **Model & WebGPU Library Manager**: Added a "Local Model Manager" dialog in settings to download and switch GGUF models and automatically deploy native WebGPU runtime libraries for hardware acceleration.

#### Apache Parquet Log Storage & Migration from bbolt
* **Columnar Parquet Storage**: Added native support for storing Syslog, SNMP Trap, NetFlow, sFlow, ARP, and polling logs in Apache Parquet format. Delivers superior compression, lightning-fast queries, and high-speed cleanup of expired logs partitioned by daily folders (`date=YYYY-MM-DD`). Parquet is default for newly created maps.
* **Safe Log Migration**: Introduced a "Log Migration" dialog to safely convert and migrate existing historical logs stored in bbolt databases to Parquet format.

#### Modern Drawing Items & twFathom-style KPI Cards
* **KPI Card Drawing Item**: Added a new "Polling Result (KPI Card)" drawing item inspired by twFathom. Features real-time sparklines, status-driven accent bars, prominent metric values, and automatic unit formatting for building clean NOC dashboard maps.
* **Drawing Item Editor Enhancements**: Redesigned drawing items with modern styling, live editor previews, a one-click "Recommended Size" button, size presets, variable autocompletion, and categorized item pickers.

#### Topology Discovery, Auto Line Connection & Layout Optimization
* **Multi-Protocol Topology Engine**: Overhauled topology discovery using LLDP, CDP, STP, FDB, and ARP. Added an auto line connection option to Discovery (connect on certainty or infer connections). The "Find Neighbors" dialog for nodes and networks now displays confidence scores, reasoning, and AI inference.
* **Automated Layouts & Right-Click Layout Optimization**: Added layout algorithm selection during auto discovery (Force-directed, Circular, Grid, Tree) and right-click canvas menu options for layout optimization with full Undo support.
* **Multiple SNMP Credentials & Sensor Auto-Mapping**: Supports registering and testing multiple SNMP credentials (communities and SNMPv3 parameters) during discovery. Improved device type detection (server, router, switch, NAS, etc.) to automatically assign suitable icons and monitoring sensors (pollings).

#### Machine Learning Anomaly Detection Expansion
* **Expanded Algorithms**: Extended anomaly detection algorithms beyond Isolation Forest and Hotelling's theory to include Mahalanobis distance, basic statistics (Z-Score), Local Outlier Factor (LOF), Autoencoders, and LSTM recurrent neural networks.
* **Syslog Report Anomaly Detection**: Ported multivariate anomaly detection to Syslog Reports, allowing feature extraction, anomaly score distribution charting, and anomalous log isolation.
* **Unified "Anomaly" Branding**: Rebranded navigation menus and buttons from "AI" to "Anomaly" with a standard distribution curve icon to clearly distinguish metric outlier detection from conversational generative AI.

#### Enhanced Notifications
* **Dependency-Aware Alerting**: Analyzes node and network dependency trees to identify the primary root cause node versus impacted downstream nodes, including this context in alert messages to suppress alert fatigue.
* **Microsoft Email Mode**: Added server-specified mode for Microsoft 365/Exchange environments.

#### Monitoring Robustness & macOS Optimizations
* **Smooth ARP Watch**: Replaced burst pings with 200ms smoothed fire-and-forget pings, preventing ARP table exhaustion (`no route to host`) on macOS and network switches.
* **Decoupled PING/TCP Engine**: Separated PING reception into dedicated Goroutines, adopted nanosecond monotonic timing for timeouts, and drained receive queues before timing out to eliminate packet loss race conditions under heavy load.
* **macOS 24/7 Monitoring Recommendations**: Added system setting guidelines to disable App Nap and power-saving throttling during screen lock.
* **Security Fixes**: Updated Echo to v4.15.3 and resolved dependencies CVE vulnerabilities.

### v2.3.0

#### STUN Global IP Inspection & Monitoring
* **STUN Information in Address Management**: Added a `[STUN]` button to the Address Management (`Address`) screen. Uses STUN servers (RFC 5389 / RFC 3489 compliant) to query the external public global IP address, mapped public port, reverse DNS hostname, local source address, round trip time (RTT), and GeoIP location for traffic heading to the internet. Supports both IPv4 and IPv6, clipboard copying, and direct links to Google Maps and VirusTotal.
* **STUN Polling Type**: Added a new native polling type `stun` to monitor public internet access IP changes. Automatically detects IP modifications, records event logs, transitions to configured alert levels, and supports custom JavaScript evaluation scripts (Otto VM).
* **Predefined Templates & AI Assist Support**: Added built-in polling templates for STUN (IPv4 and IPv6), and enhanced the AI Polling Assist feature to generate STUN polling parameters and scripts.

#### PING Diagnostics Expansion (Smokeping, MTR, and AI Explanation)
* **Four PING Modes**: Added mode switching at the top of the PING screen for Normal Ping, Smoke (high-frequency jitter & packet loss measurement), Traceroute, and MTR (My Traceroute with continuous per-hop sampling).
* **Smokeping Visualization**: Pings at 200ms burst intervals to visualize median response time, latency jitter (spread), and packet loss rate using a color-graded Smokeping chart.
* **MTR (My Traceroute)**: Automatically detects all intermediate network hops to the target, sampling each hop in real-time to display the Hop Flow Diagram, per-hop latency statistics (Sent, Avg, Best, Worst, StDev, Loss %), and hop latency profile chart.
* **PING AI Explanation**: Added an `[AI Explain]` button to send active PING, Smoke, and MTR measurement data to AI (LLM) for automated path bottleneck analysis, packet loss diagnosis, and remediation advice.

#### Smokeping Polling Monitor
* **Smokeping Polling Mode**: Added `smoke` mode to PING polling with configurable continuous burst ping count (`count=10,size=64,ttl=64`).
* **Rich Evaluation Variables**: Provides JavaScript evaluation variables including mean (`rtt`/`avg`/`mean`), minimum (`min`), maximum (`max`), median (`median`), jitter (`jitter`), packet loss rate (`loss`), loss count (`fail`), and total count (`count`). Includes built-in templates and AI Polling Assist support.

#### Downtime & SLA Aggregation & AI Explanation
* **Event Log Report Downtime & SLA Tab**: Aggregates polling failure and recovery logs to calculate overall SLA availability %, total incident count, MTTR (Mean Time To Recovery), max/total downtime, and node-by-node SLA ranking charts and incident list tables, with AI explanation support.
* **Node Report Downtime & SLA Tab**: Displays node availability %, active failure status, MTTR, max/total downtime summary KPI cards, polling item breakdown graph & table, with AI explanation support.
* **Polling Report Downtime & SLA Tab**: Calculates single polling SLA availability %, MTTR, max/total downtime, failure timeline chart, and incident list, with AI explanation support.
* **Downtime in Recovery Logs**: Event log recovery entries now explicitly record the elapsed downtime duration.

#### Node Address Auto-Resolution
* **Immediate IP/MAC Resolution**: Automatically resolves and populates IP or MAC addresses according to the node's address mode immediately after saving node configurations.

#### Security & Reliability Enhancements
* **DNS Lookup Timeout**: Standardized DNS lookup timeouts to 2 seconds across the codebase to prevent UI hangs.
* **Dependency Upgrades**: Audited and upgraded frontend and backend dependencies to address security vulnerabilities.

### v2.2.0

#### AI Explanation for All Reports
* **Tab-based AI Explanation Across All Reports**: Added an `[AI Explain]` button to the footer (left of Close button) across all 12 report screens (Node, IPAM/Address, ARP, Event Log, Syslog, Trap, NetFlow, sFlow, sFlow Counter, MQTT, Polling, Network). Sends current tab data (system resources, storage, processes, traffic flows, log statistics, etc.) to AI (LLM) for automated health diagnostics, risk evaluation, anomaly detection, and actionable remediation advice (excluding basic info tab).

#### AI Explanation for Address Management
* **Address Management AI Explanation**: Added an `[AI Explain]` button to the Address Management screen. Summarizes normal address counts and sends detailed entries of abnormal/changed addresses (duplicate/169.254 APIPA, IP changes, MAC changes) to AI (LLM) for detailed per-entry diagnosis, root-cause analysis, security/operational risk evaluation, and recommended action steps.

#### AI Explanation for Certificate Management
* **Certificate Management AI Explanation**: Added an `[AI Explain]` button to the Certificate Management (`Cert`) screen. Sends all monitored server certificate data (including normal entries, target host, port, Subject, Issuer, expiration dates, remaining days, TLS verification status, and error messages) to AI (LLM) for overall status summarization, complete certificate breakdown, risk evaluation of expired or near-expiring certificates (within 30 days), and step-by-step actionable remediation advice (CSR generation, CA renewal, web server/proxy binding, and automated renewal setup like Certbot).

#### AI-Assisted Polling Creation for Log Views
* **AI-Assisted Polling Generation**: Added AI-assisted polling creation dialog (`AIPollingAssistDialog`) to log/flow views (Syslog, SNMP Trap, MQTT, NetFlow, sFlow). Automatically generates monitoring parameters, filter conditions, Grok extraction patterns, and JavaScript scripts based on selected log entry content.

#### Polling Node Selection Enhancements
* **Mandatory Node Selection**: Required selecting a target node when registering new polling items.
* **Target Node Modification**: Enabled changing the assigned target node when editing existing polling configurations.

#### Conditional AI Feature Display
* **AI Feature Control**: AI-related action buttons and menu items (such as AI Diagnosis, AI Root Cause Analysis, AI Address Explanation, AI Certificate Explanation, AI Polling Assist, and AI Explain) across Map, Node List, Address Management, Certificate Management, Event Log, MIB Browser, Syslog, Trap, MQTT, NetFlow, and sFlow are now displayed only when AI integration is enabled.


#### UI & Layout Optimizations
* **Navigation Header & Spacing**: Improved top navigation header bar layout, component spacing, and vertical scrolling paddings across all main view components.
* **MQTT Table Enhancements**: Fixed table scrolling behavior and row detail expansion after table reloading.

### v2.1.0

#### Expanded Map Image & Data Exporting
* **Diverse Export Formats**: Export maps into Images (PNG, SVG, PDF), Diagramming formats (Draw.io XML/SVG), and Structured Data (JSON, CSV, Excel XLSX) directly from the map toolbar/menu.

#### Enhanced AI (LLM) Integration
* **Node AI Diagnosis**: Perform comprehensive multi-angle AI diagnoses of node status, related event logs, and responses via the map context menu or node list (supports copy and export).
* **Event Log AI Investigation**: AI-driven analysis of root causes and suggested remediation steps for selected event logs.
* **Polling AI Assist**: Prompt-assisted AI generation of monitoring methods, parameters, and JavaScript scripts in the polling editor.

#### Extended AI Polling (Anomaly Detection) Algorithms
* **Additional Scoring Algorithms**: Added "Hotelling's T2" and "k-NN" (k-Nearest Neighbors) anomaly detection algorithms alongside Isolation Forest.

#### Enhanced MQTT Monitoring & Visualization
* **Formatted Latest Payload View**: View and format (JSON, TEXT, HEX) the latest received payload of any MQTT topic.
* **MQTT Topic Reports**: Graphical report functionality visualizing topic message frequency and payload data volume over time.

#### UI/UX & Navigation Polish
* **Shift-Key Range Selection**: Unified Shift-click range selection (`multi+shift`) across all multi-select data tables.
* **Graph & Menu Layout Optimization**: Upgraded to ECharts v6 with optimized grid padding, legend positioning, and enhanced context menu styling.

### v2.0.0 (2026/06/27)

#### Major Frontend Stack Upgrade & Svelte 5 Migration
*   **Svelte 5 Migration**: Upgraded the frontend framework from Svelte 4 to Svelte 5. All components have been migrated to the new reactivity system, using the Svelte 5 `$props()` and `$bindable()` syntax.
*   **Technology Stack Upgrades**: Upgraded major development and runtime dependencies, including Vite 8, Flowbite Svelte v1, Tailwind CSS, and PostCSS.
*   **Flowbite Svelte Compatibility**: Refactored component properties to align with Flowbite Svelte APIs (e.g. migrating deprecated `ulClass` to `classes` in `NavUl`, and updating Spinner `size` properties).

#### DataTables DOM Isolation
*   **DOM Isolation**: Wrapped all data table elements (`<table>`) within container `<div>` blocks inside Svelte slots and Flowbite `<TabItem>` components. This prevents DataTables' internal DOM injection from deleting or breaking sibling elements (such as ECharts containers).

#### Layout, Styling & UI Polish
*   **System Page Layout**: Re-balanced chart and table heights to optimize screen space and ensure action/settings buttons remain visible.
*   **OpenTelemetry Report Layout**: Resized charts, widened table columns to prevent timestamp line-wrapping, and formatted metric values to 3 decimal places for better readability.
*   **Server Control Modal**: Re-balanced sizes and margins of status display badges (ACME, SCEP, etc.) for a cleaner design.
*   **AI Log Explanation Popup**: Optimized code block text styling in markdown overlays, ensuring text is white with no shadow.
*   **Responsive Configurations**: Adjusted checkbox spacing in various settings views to improve layout responsiveness.

#### Help Document Redesign
*   **Simplified Help Files**: Rewrote all English and Japanese help documentation files to use a simplified, table-free, HTML-tag-free manual style with unified button and action labels.

#### Security & Go Backend Enhancements
*   **Vulnerability Mitigations**: Upgraded frontend package versions, including `esbuild` to 0.28.1, to mitigate known vulnerabilities (GHSA-gv7w-rqvm-qjhr).
*   **Wails Log Routing**: Added a JS log output function to the Go backend (`LogFromJS`), routing JavaScript logs and errors directly to the Wails terminal output for easier debugging.

### v1.35.0 (2026/06/11)

#### Custom SNMP Port Configuration
*   **Custom Port Settings**: Added a custom SNMP Port field to both Node and Network configuration dialogs. SNMP operations, including polling and reporting, will now respect the customized port (defaults to 161 if set to 0).

#### MQTT Feature Enhancements
*   **Enhanced Polling Node Selection**: Enhanced the node selection logic when creating MQTT polling items from MQTT statistics. It prioritizes (1) Matching remote IP address, (2) Localhost/TWSNMP broker node, (3) Falling back to the first available node.
*   **Topic Operations**: Added "Copy Topic" and "Create Polling" options directly into the MQTT statistics list view.
*   **Auto-Cleanup of Statistics**: Added automatic cleanup of old MQTT statistics based on the configured log retention days.

#### Security & Compliance Remediations
*   **Dependency Upgrades**: Upgraded `go.opentelemetry.io/otel/sdk` to v1.43.0 (CVE-2026-39883), `go.opentelemetry.io/otel` to v1.41.0 (CVE-2026-29181), and `go-jose` to v4.1.4 (GO-2026-4945) to patch known vulnerabilities.
*   **GoSec & CodeQL Security Fixes**: Fixed several code scanning security alerts (G112, G122, G204, G306, G401, G402, G505) covering file permissions, command variables, timeouts, weak hashes, TLS, and loop pointers.
*   **SSHd Logging & Refactoring**: Resolved integer conversion warnings in the SSH server module (`logger/sshd`) and cleaned up verbosity/sensitive logs.

#### UI/UX and Translation Polish
*   **Wails Local Schema**: Introduced a local VS Code schema for `wails.json` to resolve trust-related warning messages in editors.
*   **Localization Corrections**: Corrected multiple typos, spelling mistakes, and translation inconsistencies across Japanese and English locales.

### v1.34.0 (2026/05/26)

#### Official Linux Support and Enhancements
*   **CI Auto-Build & Release Pipeline**: Added a GitHub Actions workflow (`build-linux.yml`) to automatically build and package the Linux version (`.tar.gz`).
*   **Ubuntu 24.04 Compatibility in CI**: Upgraded `WebKit2Gtk` to 4.1 to ensure compatibility and smooth building on Ubuntu 24.04 in CI.
*   **Linux Capability and Execution Instructions**: Added step-by-step instructions to the README and web docs on running twsnmpfk as a standard user with proper Linux Capabilities (`setcap` for `cap_net_bind_service` and `cap_net_raw`) rather than `sudo`.
*   **ARP Monitoring Dependency**: Documented that `net-tools` is required for Linux ARP monitoring.

#### Cleanup of Deprecated Features
*   **Removal of Unsupported SNMPv1**: Completely removed SNMPv1 options and controls from map, node, and network configuration UIs.
*   **Import & Help Docs Synchronization**: Refactored the v4 map import logic to align with the SNMPv1 deprecation, and updated corresponding English and Japanese help files (`editnetwork.md`, `editnode.md`, `mapconf.md`).

#### UI Improvements and Bug Fixes
*   **Long URL Menu Layout Fix**: Resolved a layout bug in the node right-click menu where extremely long URLs would squash the associated menu icons.
*   **Network Report VPanel Port Wrap**: Enhanced the virtual panel (VPanel) under Network/Node reports by introducing customizable Port Wrap and zoom settings.

#### Security and Maintenance
*   **Vulnerability Mitigations**: Audited and upgraded Go modules and frontend NPM dependencies to patch known security vulnerabilities.
*   **Framework Updates**: Bumped Wails framework to `v2.12.0` and upgraded TypeScript to `5.5.x`.

#### Documentation and Presentation Slide Updates
*   **Marp Presentation Theme Fix**: Resolved the "graph_paper" theme error in Marp by introducing a local `graph_paper.css` file and registering it in VS Code settings. Regrew and updated the distributable PDF slide manuals.
*   **Custom Website Headers**: Added a custom head snippet (`head-custom.html`) to the Jekyll-based web docs for easier customization of theme settings, analytics, and OGP metadata.

### v1.33.0 (2026/03/17)

#### SNMPv3 Security Enhancements
*   **Enhanced Security Modes**: Added support for SHA256/AES128 and SHA512/AES256 authentication and encryption modes, providing stronger security for SNMP monitoring.

#### Map and UI Improvements
*   **Node IP Display**: Added an option to display node IP addresses directly on the map for easier identification.
*   **Group Drawing Items**: Introduced new "group" (frame/background) drawing items to better organize nodes and areas on the map.
*   **VPanel Enhancements**: Added zoom control and port wrap control for the virtual panel (VPanel) in both node and network reports.
*   **Clean Map Style**: Removed the background rectangle for unselected nodes to provide a cleaner and less cluttered map interface.

#### Drawing Item Enhancements
*   **Opacity Support**: Added support for setting the opacity (transparency) of drawing items.
*   **Background Image UI**: Improved the user interface for background image settings, making it more intuitive to customize map backgrounds.

#### Security and Maintenance
*   **Vulnerability Fixes**: Updated Go and npm dependencies to address the latest security concerns.

### v1.32.0 (2026/02/27)

#### AI (LLM) Integration Features
*   **MIB Browser Enhancements**: Added natural language MIB search and AI-powered MIB object explanation.
*   **Log Analysis Support**: Integrated AI explanations for NetFlow, Syslog, and SNMP Trap logs.
*   **Periodic Report Summarization**: Added an AI-driven summary feature for periodic reports to quickly grasp network status.
*   **Multi-Provider Support**: Supports multiple LLM providers including Gemini (Google AI), OpenAI, Anthropic (Claude), and Ollama (local LLM).

#### Map and Display Improvements
*   **SVG Format Support**: Added support for SVG node images on maps, ensuring high quality at any scale.
*   **Node Display Adjustments**: Optimized icon sizing and layout based on node selection status.
*   **Component Refactoring**: Reusable "Neko" animation component for consistent UI across MIB Browser and other views.

#### Security and Maintenance
*   **Vulnerability Fixes**: Updated Go and npm dependencies to address security concerns.
*   **Documentation Update**: Separated README into English and Japanese versions for better maintainability.
*   **Bug Fixes**: Resolved translation issues in LLM settings and fixed minor UI typos.
