---
title: TWSNMP FK
layout: default
---

[日本語の説明](./index_ja.html)

# TWSNMP FK
Most popular SNMP manager in Japan

![](./images/appicon.png){: width="256" }



## About

TWSNMP is an SNMP manager that supports the most popular SNMPv3 in Japan for over 20 years.
It is TWSNMP FK that has been reprinted with the latest machine technology in 2023.
The TWSNMP FC that runs on the container is accessed from the web browser, but the FK is a desktop app and does not require a browser.


## Microsoft Store
Windows version

[Microsoft Streo](https://www.microsoft.com/store/apps/9nsqn46p0mVL)

You can buy it.


![](./images/en/store_ms_store.png){: width="95%" }


## App Store

The Mac version is

[Apple App Store](https://apps.apple.com/jp/app/twsnmpfk/id6468539128)

You can buy it.

![](./images/en/store_app_store.png){: width="95%"}


### Notes for 24/7 Monitoring on macOS

macOS enforces aggressive power-saving and background throttling policies (screen saver, display sleep, lock screen). To ensure stable and continuous 24/7 network monitoring, configure the following macOS settings (especially important when sharing a display between multiple PCs using input switching):

1. **"Lock Screen" Settings**:
   - **Turn display off when inactive**: **[Never]**
   - **Start Screen Saver when inactive**: **[Never]**
   - **Require password after screen saver begins or display is turned off**: **[Never]**
   > *Note: When the screen is locked or the screen saver starts, macOS suspends background socket communication and timer interrupts, causing false polling timeouts.*

2. **"Energy Saver" Settings**:
   - **Prevent automatic sleeping when the display is off**: **[Enabled]**
   - **Put hard disks to sleep when possible**: **[Disabled]**
   - **Wake for network access**: **[Enabled]**
   > *Note: Hard disk sleep may cause I/O stalls during spin-up, temporarily pausing database write operations.*

3. **"Privacy & Security" > "Advanced..." Settings**:
   - **Log out automatically after inactivity**: **[Disabled]**


## Linux Version

You can download the package (`.tar.gz` format) from the GitHub Releases.

### Notes for Running on Linux

In Linux environments, running the application as a normal user will result in permission errors during startup (e.g., raw socket permission error for ICMP Ping, or port binding permission error for privileged ports under 1024 like 514 for Syslog or 162 for Trap).

To resolve this securely, **do not run the application directly with `sudo`** (which will break connection to the X11/Wayland display server, preventing the GUI from launching). Instead, grant the executable the required Linux Capabilities to bind to privileged ports and use raw sockets, and then run it as a normal user.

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


## Starting TWSNMP FK
In the case of Windows, start from the start menu to the Mac OS in your favorite method, such as from the launcher.Welcome to the screen.Start with the <Start> button.Stop the program with the <Stop> button.The explanation screen of how to use it is displayed with the <Help> button.
<!-- _class: tinytext -->

![](./images/en/start_app.png){: width="95%"}


## Select a folder to save data
Click the <Start> button on the screen to display a dialog to select a folder to save the data.Please select a folder.You can also create a new one.

![](./images/en/start_select_folder.png){: width="95%"}


## First map
Select a new folder and start a map without node.After a while, the log will be displayed.

![](./images/en/first_map.png){: width="95%"}


## Flow of the first map creation
The flow of creating a map is

- Click the appropriate position on the map
- Start "Automatic discovery" from the menu
- The IP address range to be searched
- Precrose automatic discovery
- Move node on map
- Line connection

You can now search for PCs, routers, servers, etc. connected to the managed network and register on the map.

## New Features

TWSNMP FK is continuously enhanced with new features. Here are the main new features and improvements added in v2.11.0 and earlier releases.

### New Features in v2.11.0

#### nwdiag Network Diagram Report & PlantUML Export
- **Network Diagram Report (`nwdiag`)**: Added a new **Network Diagram** tab to Comprehensive Report that automatically generates horizontal-bus IPv4 subnet diagrams (SVG) from map nodes, networks, lines, ARP tables, and VLAN data.
- **Interactive Controls & Subnet Customization**: Includes **Diagram**, **PlantUML**, and **Subnet Settings** sub-tabs with aggregation prefix selection, VLAN grouping, line-based bridge inference, ARP host inclusion, leaf range collapsing, short IP notation, state indicators, and per-subnet name/color/order customization.
- **PlantUML Export**: Added one-click PlantUML (`nwdiag`) copy and `.puml` download in the report, plus **PlantUML (nwdiag)** export in the Map Export dialog.

#### Device Panel View Mode & 38 Built-in / Custom Device Models
- **Device Panel Display Mode**: Network nodes can switch between **Standard grid** and **Device panel** mode to render chassis / custom device images with live port LEDs and connected link lines directly on the map.
- **38 Built-in Models across 12 Vendors**: Bundled built-in panel definitions for 38 major network devices (Yamaha, Cisco, Allied Telesis, Aruba, Buffalo, Fortinet, Juniper, MikroTik, NEC, TP-Link, Ubiquiti, Arista) with SNMP (`sysDescr` / `ENTITY-MIB`) auto-detection.
- **Custom Device Management & Port Calibration**: Added **Settings → Device Panel** and Network Editor support to register custom device models (PNG/JPEG/WebP/SVG images, SNMP match rules, JSON import/export) and an interactive **Port Coordinate Calibration** modal with drag positioning and 2-point grid alignment.

#### Topology Discovery, Auto Connect & Auto Layout Enhancements
- **Seed Recursive Discovery & Progress Improvements**: Added **Seed Recursive Discovery** (seed IPs, max hops, max nodes, allowed CIDRs, mDNS/SSDP/Traceroute supplement) alongside IP Range Scan, with phased execution progress and improved stop responsiveness.
- **Auto Connect & Speculative Line Approval**: Added **Auto Connect** (Strict: LLDP/CDP/gNMI/SSH; Speculative: including FDB/Traceroute/AI) to the map context menu, and **Approve / Reject Speculative Line** actions to the line context menu.
- **Auto Layout & Position Lock**: Improved line-crossing minimization, added **VLAN/Subnet Cluster** layout mode, and added **Lock / Unlock Position** to node and network context menus.
- **gNMI / SSH Topology Collection & Diagnostics**: Added gNMI/SSH neighbor discovery for regular nodes, **gNMI Tool** launch from the network node context menu, and phased progress with auth/connection/timeout/host-key diagnostic hints in Find Connection.

#### Independent SNMP/SSH/gNMI Settings, Bulk Clear & Fixes
- **Independent Protocol Settings**: Added independent ON/OFF toggles and separate credentials/ports for **SNMP**, **SSH**, and **gNMI** in Node Editor and Network Editor.
- **Clear All Map Elements (Testing)**: Added a confirmation-gated (`CLEAR MAP`) bulk-clear action for map elements under Map Settings → Advanced Operations while preserving map configuration, PKI, notifications, and logs.
- **Bug Fixes & Security Updates**: Separated periodic DNS resolution for fixed-hostname nodes from ARP watch, added SMTP HELO/Message-ID fallback for non-ASCII hostnames, fixed first-time SSH key save overwriting/ghost node creation and off-canvas dragging, and updated `brotli` (v1.2.7), `vite`, and `postcss-selector-parser`.

### New Features in v2.10.0

#### Map Line Display, Formatting & Interaction Enhancements
- **Separated Polling Measurement & Static Info**: `Polling for information` no longer overwrites static `Information`; when both are configured, the line displays `measurement (info)`.
- **Traffic Rate (`bps`) & Measurement Formatting**: Formats line traffic (`bps`/`obps` and SNMP `ps` mode octets) in **bits/sec** (`bps`, `Kbps`, `Mbps`, `Gbps`) with bidirectional `↓rx / ↑tx` display and combined RX + TX line width scaling, plus PING RTT/loss and count formatting.
- **Line Context Menu, Hover Tooltip & Editor Improvements**: Added right-click **Line Menu** (`Edit Line`, `Node 1/2 Polling Detail`, `Info Polling Detail`, `Correlation Analysis`, `Disconnect Line`), line hover tooltips, double-click to edit, `[Node Name]`-prefixed polling options, **Map Display Preview**, and inline disconnect confirmation.

#### UI & MIB Improvements
- **Fixed Modal Heights & Layout Optimization**: Standardized modal heights and layouts across dialogs and report screens to prevent vertical size jumping when content changes dynamically.
- **Cisco EnvMon MIB Fix**: Fixed Cisco EnvMon MIB OIDs in `mib.txt`.

### New Features in v2.9.0

#### TLS Post-Quantum Cryptography (PQC) Readiness Monitoring
- **New `pqc` Mode for `tls` Polling**: Added `pqc` mode and the **TLS PQC readiness check** template to verify PQC key exchange (`kex`), full PQC readiness including ML-DSA certificates (`full`), or specific algorithms (`X25519MLKEM768`, `SecP256r1MLKEM768`, etc.).
- **Certificate Monitor & MCP Tool Enhancements**: Added a **PQC** status badge column (`full`, `kex`, `cert`, `none`) and expandable TLS details (TLS Version, Key Exchange, Signature Algorithm, PQC Readiness) to the Server Certificate Monitor, and exposed these fields via `get_server_certificate_list`.

#### SSH Config Backup, Batch Command Execution & Ed25519
- **SSH Config / Batch Execution Modal**: Added **SSH Config/Exec** to Node List for multi-node configuration backup (with change detection and history comparison) and batch command execution using presets for Cisco, Yamaha, OpenWrt, and Linux.

![SSH Config Backup / Batch Exec](images/en/node_list_ssh_batch.png)

- **Ed25519 SSH Key Generation**: Switched generated SSH keys from RSA 4096 to Ed25519 and improved the SSH public key modal layout.

#### NetJSON Export, GIS Map Links, Polling Tolerance & MIB Templates
- **NetJSON (OpenWISP) Export**: Added standard NetJSON `NetworkGraph` format to Map Export.

![Map Export (NetJSON)](images/en/map_export.png)

- **GIS Map Link Rendering**: Added a **Show Links** toggle to the Location (GIS) map to draw network links between nodes.
- **Polling Fail/Repair Tolerance**: Added `FailTolerance` and `RepairTolerance` (seconds) to polling settings to prevent flapping alerts on transient state changes.
- **Cisco Wi-Fi & Mobile MIB Templates**: Added MIB definitions and polling templates for Cisco WLC Wi-Fi client overload/zero-client detection, Cisco internal temperature, and LTE/5G cellular RSSI monitoring.

#### Embedded Local AI (tensai) & Security Updates
- **PLaMo 3 & YaRN RoPE Support**: Updated `github.com/mattn/tensai` to v0.0.37, adding support for PLaMo 3, YaRN RoPE context scaling, and model-specific prompt formatting (PLaMo 3, Gemma, Llama, ChatML).
- **Security Updates**: Updated `dompurify` and OpenTelemetry Collector dependencies.

### New Features in v2.8.0

#### Global Environmental, Disaster & Space Weather Monitoring (`env` Polling)
- **New `env` Polling Type**: Added dedicated open-API polling for `weather` (Open-Meteo temperature, humidity, pressure, 3h pressure diff, CAPE, wind), `quake` (P2PQuake / JMA / USGS earthquakes), `liden` (JMA LIDEN / Open-Meteo lightning strikes), and `space` (NOAA SWPC GOES X-ray solar flares and Planetary Kp-index).
- **Shared Caching & Coordinate Auto-Resolution**: Implemented `singleflight` request deduplication, per-source TTL caching, stale-if-error fallback, and automatic coordinate resolution from node location, GeoIP, or map center.
- **Earth & Disaster Report & Map Integration**: Added the **Earth & Disaster** sub-tab with KPI summary cards to the Environmental Sensors report, plus formatting presets for map Drawing Items.

#### Polling Correlation Analysis (Statistics & tensai ML)
- **Correlation Discovery & Pair Analysis**: Added all-vs-all / 1-vs-N correlation discovery and detailed pair analysis across polling log time-series (same or different nodes).
- **Algorithms**: Supports **Pearson**, **Spearman**, **Kendall**, **Cross-Correlation**, **Distance Correlation**, and tensai ML algorithms (**Neural MLP**, **LSTM**, **kNN Regime**).
- **UI & MCP Integration**: Added the **Correlation Analysis** tab in Report (with batch log loading optimization, progress/cancel, correlation network, time-series, scatter, lag profile, and variable matrix charts), **Find Correlation** / **Correlation** buttons in Polling List, and new MCP tools (`analyze_polling_correlation`, `discover_polling_correlations`).

#### Reliability, Performance, LLM & Security Improvements
- **Long-Running UI & SLA Fixes**: Fixed UI responsiveness degradation and memory leaks during long-running sessions, and improved Node Downtime SLA polling grouping, ongoing status, and layout.
- **Direct Gemini REST API Client & Retry**: Replaced `langchaingo` googleai with a direct Gemini REST API client with retry logic for transient errors.
- **Security Fixes**: Addressed CodeQL and Dependabot alerts.

### New Features in v2.7.0

#### OpenTelemetry (APM) Telemetry Polling
- **New `otel` Polling Type**: Poll and alert directly on received OpenTelemetry telemetry (metrics, trace spans, heartbeats) with automatic node state and event log integration.
  - `metric` mode: Monitor application metrics (Gauge, Sum, Count, Min, Max) and elapsed time against thresholds.
  - `trace` mode: Monitor error rate (%), average duration, and P95 duration per service/span, detecting span errors.
  - `heartbeat` mode: Detect telemetry reception stoppage/timeout from microservices and OTel agents.
- **One-Click Polling Creation**: Added a direct **"Add Polling"** action button on the OpenTelemetry screen (Metrics and Traces tabs) to create pre-populated polling items from any selected row.

![OpenTelemetry Metrics & Add Polling](images/en/otel.png)

![OpenTelemetry Polling Settings](images/en/polling_otel.png)

#### AI / LLM Operational Monitoring
- **LLM Modes for HTTP Polling**: Added `llm/openai` (OpenAI/vLLM `/v1/models`) and `llm/ollama` (Ollama `/api/tags`) modes to HTTP polling, supporting API authentication, available model counts, and latency (`rtt_ms`) health checks.

#### System Screen Overhaul & Receiver Port Monitoring
- **Status & Resource Monitor Tabs**: Split the System screen into **Status** (daemon health, version, clock, CPU/Memory/Disk KPIs, and receiver status) and **Resource Monitor** (chronological resource charts and history table) tabs.
- **Receiver Status & Port Conflict Detection**: Added live operational status monitoring (`running`, `stopped`, `error`) and port conflict error detection for built-in receiver servers (Syslog, SNMP Trap, NetFlow, sFlow, MQTT, OpenTelemetry gRPC/HTTP, ARP Watch, SSH, TCP).

![System Status & Receiver Monitoring](images/en/system.png)

#### Unified KPI Summary Cards & Report Summary Tables
- **List View KPI Cards**: Added unified KPI summary cards at the top of the **Node List**, **Polling List**, and **Address List** screens for instant visibility into operational health and counts.
- **Report Summary Cards & Tables**: Added KPI summary cards and aggregation tables to graph-based report screens (**Syslog**, **SNMP Trap**, **NetFlow**, **sFlow**, **sFlow Counter**, **ARP**, **MQTT**, and **AI**).

#### MCP Server Tool & Prompt Expansion
- **Expanded Tools & Prompts**: Added `get_otel_metrics`, `get_otel_traces`, `get_sensor_list`, `get_report_summary`, plus node/polling/line/network CRUD and analytics tools and extended MCP prompt templates.

#### Performance, Reliability & Security Fixes
- **Streaming Parquet Migration**: Converted log storage Parquet migration to streaming processing to prevent freezes and OOM errors on large databases.
- **LLM Timeout & Log Sorting**: Extended periodic report AI summary timeout, added log limit sorting, and adjusted topology inference timeout.
- **UI / i18n & Security**: Fixed navbar language toggle display (`JA`/`EN`), reactive DataTable header/chart updates on language switching across list/report/resource monitor views (plus safe DataTable re-initialization and single-line `Last Seen` in WinLogReport), and upgraded `excelize` to v2.11.1 to resolve GHSA-fq3v-74gv-27gm (CVE-2026-107223).

### New Features in v2.6.0

#### Comprehensive Report Suite & Sensor Monitoring (Ported from TWSNMP NEO)
- **Integrated Report View (Report)**: Ported the comprehensive report engine and data models (`logreport` package) from TWSNMP NEO, adding a new "Report" item to the top navigation. Aggregates, visualizes, and analyzes data collected from diverse sensors and endpoint agents across dedicated tabs.
- **Sensor Collection & Health Monitoring (Sensors Tab)**: Supports health state tracking, sensor types, sent/received message statistics, and last seen timestamps for external sensors including `twWifiScan`, `twBlueScan`, `twpcap`, `twwinlog`, and `twagentneo`. Includes telemetry and resource monitor modals, with full i18n support for sensor state change event logs.
- **Wi-Fi AP Report (Wi-Fi AP Tab)**: Displays detected Wi-Fi access points (SSID, BSSID, RSSI, channel, vendor) and channel distribution charts.
- **Bluetooth Report (Bluetooth (BLE) Tab)**: Displays BLE beacon/device discovery lists, vendor share pie charts, and RSSI signal strength distribution graphs.
- **Environmental Sensors Report (Environmental Sensors Tab)**: Aggregates and charts readings from SwitchBot and other environmental sensors (temperature, humidity, pressure, CO2), smart power plugs, and motion sensors.
- **Pcap Packet Analysis Report (Pcap Packet Analysis Tab)**: Analyzes packet captures from twpcap, providing breakdown statistics for EtherTypes, DNS queries and responses (with cached reverse lookup), RADIUS authentication flows, and TLS encrypted session flows.
- **Windows Events Report (Windows Events Tab)**: Aggregates and audits Windows security event logs (Event ID, logon/logoff, account management, Kerberos authentication) from twwinlog, featuring KPI cards and detailed event modals.
- **twagentneo Agent Report (twagentneo Tab)**: Monitors operational status, system resources, AI threat detection (via tensai), File Integrity Monitoring (FIM), Security Configuration Assessment (SCA), and process TCP communication flows from twagentneo agents.

![Comprehensive Report (Sensors & Health Monitoring)](images/en/sensor_report.png)

#### In-App GUI Language Switching (Japanese / English)
- **Instant Reactive Switching**: Added language switching buttons to the Top navigation bar, Welcome screen, and Map Config dialog. Instantly toggles between Japanese and English across all UI components without requiring application restarts or reloads.
- **Persistence & CLI Priority**: Persists the selected language in local storage and the map database (bbolt config bucket). The `-lang` command-line flag takes highest priority when specified, falling back to the OS locale if omitted.
- **Comprehensive Multi-Language Coverage**: Expanded multi-language (i18n) localization to newly added report screens and OpenTelemetry tables and DataTables.

#### OpenTelemetry (OTel) Trace Time Range & UI Enhancements
- **Presets & Time Range Modal**: Added quick time range presets (e.g. 1h, 6h, 24h) and an interactive custom date/time range modal to the OTel Trace screen.
- **Chart-Linked Filtering**: Supports interactive time range filtering synchronized with the trace latency time-series chart.

![OpenTelemetry Traces](images/en/otel_4.png)

#### Node Memo Appearance Images
- **Device Appearance Photos**: Added the ability to register and preview photos and appearance images in node memos, enabling fast physical device identification directly from node reports.

#### Map & Drawing Item Improvements & Stability
- **Background Image Dialog Enhancements**: Added aspect ratio locking, size presets, and live placement preview.
- **Drawing Item Fixes**: Resolved an issue where previously added images reappeared when creating new drawing items, fixed gauge title visibility bugs, and improved editor preview consistency.
- **Freeze Prevention & Update Throttling**: Eliminated screen freezing during map interactions and properly throttled/paused periodic map refreshes while dialogs are open.
- **Availability & SLA Display**: Improved Node Report SLA/Availability tab to display pollings without failure history and resolved overlapping text on SLA target lines.

#### UI Standardization & Polish
- **Standardized Dialogs & Input Heights**: Widened configuration dialogs and unified input/select heights (`h-9 text-xs`) for enhanced readability and ease of use.
- **Log Search Dialog Overhaul**: Widened the modal, unified control heights, prevented window resizing glitches, and added quick time range buttons.
- **Table Layout Polish**: Optimized Syslog Normalized Analysis table with text wrapping to eliminate horizontal scrolling, and adjusted Node Report tab styling to fit neatly on a single line.

#### Security, Upgrades & Bug Fixes
- **Server Port Release**: Fixed an issue where the port was not properly released upon stopping the ACME server.
- **PKI Fix**: Corrected Base64 encoding in EST certificate response handling (`sendESTPKCS7Response`).
- **Accessibility (a11y) Fixes**: Resolved accessibility warnings on node image previews and MIB browser tables.
- **Dependency Upgrades**: Upgraded Wails to v2.17.1, gosnmp to v1.47.0, Echo to v4.16.1, go-jose to v4.1.6, vite, and dompurify to address known vulnerabilities.

### New Features in v2.5.0

#### Major PKI Enhancements (EST RFC 7030 & ACME Improvements)
- **Integrated EST (RFC 7030) Server**: When the ACME server is enabled, RFC 7030 compliant EST (Enrollment over Secure Transport) services are automatically served over the same HTTPS port. Supports root CA certificate retrieval (`/.well-known/est/cacerts`), CSR enrollment (`simpleenroll`), and renewal (`simplereenroll`) on standard and labeled endpoints.
- **mTLS / HTTP Basic Authentication & Node Matching**: EST requires either mTLS with a valid client certificate issued by this CA or HTTP Basic Authentication using the node's password/username. Strictly verifies that CSR SANs (DNS, IP, RFC 4043 PermanentIdentifier), Subject CN, or client IP match a registered node on the map.
- **Extended ACME Challenge Support**: Added support for `DNS-01` challenges (including wildcard `*.example.com` certificates and base-domain node matching) and `IP-01` challenges (RFC 8738 for IPv4/IPv6 via `http-01` and `tls-alpn-01`).
- **Device Attestation**: Supports hardware device attestation for Apple Managed Device Attestation (`apple`, iOS 16 / iPadOS 16 / macOS 14+) and YubiKey PIV / Smallstep (`step`). Embeds RFC 4043 `PermanentIdentifier` (OID `1.3.6.1.5.5.7.8.3`) in certificate SANs to correlate with node serial numbers or UDIDs.

![PKI Server Control (ACME/EST)](images/en/pki_server_control.png)

#### Local LLM (tensai v0.0.35) Stability & Expanded Preset Models
- **Updated Engine & Optimization**: Upgraded `tensai` to v0.0.35 with automatic detection and optimization for ARM64 NEON SIMD environments.
- **Expanded Preset Models**: Added high-efficiency, lightweight models to the Model Manager presets, including Qwen2.5, Qwen3, LLM-jp, Gemma, SmolLM, and Phi.
- **Robust Inference & UI Polish**: Fixed type assertions in GGUF tokenizer creation to ensure stable inference, removed pseudo-fallback responses in favor of accurate error reporting, and switched model deletion to an inline confirmation UI.

![Local Model Manager](images/en/llm_local_model.png)

#### Revamped IP Address Management (IPAM) Report
- **Subnet Relative Density Heatmap**: Introduced a 100-bucket normalized utilization density heatmap (0%–100%) to provide a rapid, lightweight visual overview across large and enterprise-scale networks.
- **Hierarchical Drill-Down**: In wide address spaces, aggregates utilization into /24 subnet blocks and allows users to click and drill down into individual host assignments (1–254).
- **Subnet Range Table & Inline Search**: Lists all managed subnet ranges with Start/End IP, pool size, used count, and usage rate. Added real-time search and highlighting by hostname, IP address, or MAC address.

![IP Address Usage Status (IPAM)](images/en/address_list_ip_address_usage_status.png)

#### Polling Editor Improvements
- **Dynamic Mode Selection**: Automatically presents an interactive dropdown of available modes when selecting a monitoring type (supports PING, SNMP, HTTP, TCP, TLS, DNS, SSH, gRPC, Syslog, NTP, STUN, etc.).
- **Dynamic Parameter & Script Guidance**: Contextually displays input placeholders, configuration hints, and usable script evaluation variables based on the selected type and mode.

![Polling Editor (Dynamic Mode & Guidance)](images/en/polling_list_edit_polling.png)

#### MIB Browser / Tree & gNMI Tool Usability
- **Improved MIB Tree Usability**: Supports single-click selection to apply OIDs immediately, preserves tree expansion state, and shows MIB object descriptions on hover via tooltips.
- **Keyboard Shortcuts**: Added `Cmd/Ctrl + Enter` shortcuts in MIB Browser and gNMI Tool to quickly trigger data retrieval, and `Esc` to close.
- **gNMI Tool Optimization**: Optimized layout responsiveness and unified multi-language (i18n) terminology.

#### macOS Tahoe / WebKit Deadlock Resolution & Stability
- **macOS Tahoe WebKit Deadlock Fix**: Replaced native WebView reload with content layer reload (`window.location.reload()`) to prevent deadlock in macOS Tahoe's WebKit/CVDisplayLink, eliminated periodic reloads, and strengthened the map polling loop.
- **Performance Enhancements**: Optimized log store format checks on settings dialog open by skipping unnecessary bbolt scans, eliminating UI opening delays. Fixed an unresponsive issue when opening the OpenTelemetry log tab.
- **Security & Vulnerability Fixes**: Resolved CVE vulnerabilities across dependencies including excelize, postcss-selector-parser, devalue, dompurify, and opentelemetry.

### New Features in v2.4.0

#### Threat Detection & Compliance Auditing with Sigma Rules
- **Sigma Rule Engine Integration**: Natively integrated the open-standard Sigma rule engine for log threat detection. Includes 75 embedded rule packs covering Linux authentication/system security, network threats, Windows AD/client attacks, web application attacks, and Wazuh compliance auditing.
- **Syslog Report Sigma Analysis**: Added a "Sigma Detection" tab to the Syslog Report. Visualizes findings with severity breakdowns (Critical, High, Medium, Low), top detected rules and tags, and timeline trends. Includes a detailed rule detection table and AI (LLM) explanation for threat triage and remediation guidance.
- **Sigma Polling & Custom Rules**: Added a `sigma` mode to `log` polling along with a predefined "Syslog Threat Detection (Sigma)" template to monitor incoming log streams in real-time. Supports auto-loading custom Sigma rules placed in the data folder (`datastore/sigma`).

![Syslog Sigma Detection](images/en/syslog_sigma.png)

#### Embedded Local LLM with tensai & WebGPU Management
- **Native Local LLM Execution**: Integrated the `tensai` local LLM engine, enabling AI-assisted diagnostics and explanations entirely offline without external cloud APIs (OpenAI, Anthropic, Gemini) or separate server daemons (Ollama).
- **Model & WebGPU Library Manager**: Added a "Local Model Manager" dialog in settings to download and switch GGUF models and automatically deploy native WebGPU runtime libraries for hardware acceleration.

![Local Model Manager](images/en/llm_local_model.png)

#### Apache Parquet Log Storage & Migration from bbolt
- **Columnar Parquet Storage**: Added native support for storing Syslog, SNMP Trap, NetFlow, sFlow, ARP, and polling logs in Apache Parquet format. Delivers superior compression, lightning-fast queries, and high-speed cleanup of expired logs partitioned by daily folders (`date=YYYY-MM-DD`). Parquet is default for newly created maps.
- **Safe Log Migration**: Introduced a "Log Migration" dialog to safely convert and migrate existing historical logs stored in bbolt databases to Parquet format.

![Log Migration Dialog](images/en/log_migration.png)

#### Modern Drawing Items & twFathom-style KPI Cards
- **KPI Card Drawing Item**: Added a new "Polling Result (KPI Card)" drawing item inspired by twFathom. Features real-time sparklines, status-driven accent bars, prominent metric values, and automatic unit formatting for building clean NOC dashboard maps.
- **Drawing Item Editor Enhancements**: Redesigned drawing items with modern styling, live editor previews, a one-click "Recommended Size" button, size presets, variable autocompletion, and categorized item pickers.

![KPI Card Drawing Item](images/en/map_drawitem_kpi.png)

#### Topology Discovery, Auto Line Connection & Layout Optimization
- **Multi-Protocol Topology Engine**: Overhauled topology discovery using LLDP, CDP, STP, FDB, and ARP. Added an auto line connection option to Discovery (connect on certainty or infer connections). The "Find Neighbors" dialog for nodes and networks now displays confidence scores, reasoning, and AI inference.
- **Automated Layouts & Right-Click Layout Optimization**: Added layout algorithm selection during auto discovery (Hierarchical / Tree, Cluster / Hub & Spoke, Categorized by device type) and right-click canvas menu options for layout optimization with full Undo support.
- **Multiple SNMP Credentials & Sensor Auto-Mapping**: Supports registering and testing multiple SNMP credentials (communities and SNMPv3 parameters) during discovery. Improved device type detection (server, router, switch, NAS, etc.) to automatically assign suitable icons and monitoring sensors (pollings).

![Discovery v2.4.0](images/en/map_discover_v24.png)
![Map Layout Menu](images/en/map_layout_menu.png)
![Find Neighbors](images/en/node_find_neighbor.png)

#### Machine Learning Anomaly Detection Expansion
- **Expanded Algorithms**: Extended anomaly detection algorithms beyond Isolation Forest and Hotelling's theory to include Mahalanobis distance, basic statistics (Z-Score), Local Outlier Factor (LOF), Autoencoders, and LSTM recurrent neural networks.
- **Syslog Report Anomaly Detection**: Ported multivariate anomaly detection to Syslog Reports, allowing feature extraction, anomaly score distribution charting, and anomalous log isolation.
- **Unified "Anomaly" Branding**: Rebranded navigation menus and buttons from "AI" to "Anomaly" with a standard distribution curve icon to clearly distinguish metric outlier detection from conversational generative AI.

![Syslog Anomaly Detection](images/en/syslog_anomaly.png)

#### Enhanced Notifications
- **Dependency-Aware Alerting**: Analyzes node and network dependency trees to identify the primary root cause node versus impacted downstream nodes, including this context in alert messages to suppress alert fatigue.
- **Microsoft Email Mode**: Added server-specified mode for Microsoft 365/Exchange environments.

#### Monitoring Robustness & macOS Optimizations
- **Smooth ARP Watch**: Replaced burst pings with 200ms smoothed fire-and-forget pings, preventing ARP table exhaustion (`no route to host`) on macOS and network switches.
- **Decoupled PING/TCP Engine**: Separated PING reception into dedicated Goroutines, adopted nanosecond monotonic timing for timeouts, and drained receive queues before timing out to eliminate packet loss race conditions under heavy load.
- **macOS 24/7 Monitoring Recommendations**: Added system setting guidelines to disable App Nap and power-saving throttling during screen lock.

### New Features in v2.3.0

#### STUN Global IP Inspection & Monitoring
- **STUN Information in Address Management**: Added a `[STUN]` button to the Address Management view to inspect external public IP, mapped port, reverse DNS, local address, RTT, and GeoIP via STUN servers (supports IPv4/IPv6, copy to clipboard, and direct links to Google Maps/VirusTotal).
- **STUN Polling Monitor**: Added a new native polling type `stun` to monitor public internet IP changes, automatically detecting modifications, logging events, triggering alerts, and executing Otto JavaScript evaluation scripts with predefined templates.

#### PING Diagnostics Expansion (Smokeping, MTR, AI Explanation)
- **Four Operation Modes**: Easily switch between Normal Ping, Smoke (high-frequency jitter & packet loss measurement), Traceroute, and MTR (My Traceroute with continuous per-hop sampling) at the top of the PING window.
- **Smokeping Visualization**: Measures response times and packet loss via 200ms burst pinging, visualizing median RTT, latency spread, and loss intensity with color gradations.
- **MTR (My Traceroute)**: Automatically detects all intermediate hops along the path to the target, sampling each hop in real-time to display the Hop Flow Diagram, per-hop latency statistics (Sent, Avg, Best, Worst, StDev, Loss %), and hop latency profile chart.
- **PING AI Explanation**: Added an `[AI Explain]` button to send active PING, Smoke, and MTR measurement data to AI (LLM) for automated path bottleneck analysis, packet loss diagnosis, and remediation advice.

#### Smokeping Polling Monitor
- **Smokeping Polling Mode**: Added `smoke` mode to PING polling with configurable continuous burst ping count (`count=10,size=64,ttl=64`).
- **Rich Evaluation Variables**: Provides JavaScript evaluation variables including mean (`rtt`/`avg`/`mean`), minimum (`min`), maximum (`max`), median (`median`), jitter (`jitter`), packet loss rate (`loss`), loss count (`fail`), and total count (`count`). Includes built-in templates and AI Polling Assist support.

#### Downtime & SLA Aggregation & AI Explanation
- **Downtime & SLA Tabs across Reports**: Added "Downtime & SLA" tabs to Event Log, Node, and Polling reports. Displays overall availability %, incident counts, MTTR, max/total downtime, ranking charts, and detailed incident breakdown tables, with AI explanation support.
- **Downtime in Recovery Logs**: Event log recovery entries now explicitly record the elapsed downtime duration.

#### Node Address Auto-Resolution
- **Immediate IP/MAC Resolution**: Automatically resolves and populates IP or MAC addresses according to the node's address mode immediately after saving node configurations.

### New Features in v2.2.0

- **AI Explanation for All Reports**: Added an `[AI Explain]` button to the footer (left of Close button) across all 12 report screens (Node, IPAM/Address, ARP, Event Log, Syslog, Trap, NetFlow, sFlow, sFlow Counter, MQTT, Polling, Network). Sends current tab data (system resources, storage, processes, traffic flows, log statistics, etc.) to AI (LLM) for automated health diagnostics, risk evaluation, anomaly detection, and actionable remediation advice (excluding basic info tab).
- **Address Management AI Explanation**: Added an `[AI Explain]` button to the Address Management view. Summarizes normal address counts and sends detailed entries of abnormal/changed addresses (duplicate/169.254 APIPA, IP changes, MAC changes) to AI (LLM) for detailed per-entry diagnosis, root-cause analysis, security/operational risk evaluation, and recommended action steps.
- **AI-Assisted Polling Creation from Log Views**: When selecting a log entry in Syslog, SNMP Trap, MQTT, NetFlow, or sFlow log views with AI enabled, an `[AI Assist]` button appears. The AI automatically analyzes the selected log/data and suggests suitable polling types, parameters, filter expressions, Grok extraction patterns, and JavaScript scripts.
- **Conditional AI Feature Controls**: AI-related action buttons (AI Diagnosis, AI Investigation, AI Address Explanation, AI Assist, AI Explain) across all screens (Map, Node List, Address Management, Event Log, MIB Browser, Syslog, Trap, MQTT, NetFlow, sFlow, Polling) are dynamically displayed only when AI integration is enabled.
- **Polling Target Node Selection & Editing**: Required target node selection upon creating new polling entries, and enabled changing the target node when editing existing polling entries.

### New Features in v2.1.0

- **Expanded Map Exporting**: Export maps to various formats, including Images (PNG, SVG, PDF), Diagramming (Draw.io XML/SVG), and Structured Data (JSON, CSV, Excel XLSX).
- **Enhanced AI (LLM) Integration**:
  - **Node AI Diagnosis**: Automatically diagnose node status, related logs, and response behaviors via AI (LLM) from map context menus or node lists (supports copy and export).
  - **Event Log AI Investigation**: AI-driven analysis of root causes and suggested actions for selected event logs.
  - **Polling AI Assist**: Prompt-based AI assistant for generating and suggesting monitoring types, parameters, and scripts in the polling editor.
- **Extended AI Polling Algorithms**: Added "Hotelling's T2" and "k-NN" (k-Nearest Neighbors) algorithms alongside Isolation Forest for anomaly detection.
- **Enhanced MQTT Features**: Formatted viewer for the latest received payload (JSON/TEXT/HEX) and MQTT topic statistical report charts.
- **Improved Table Navigation**: Multi-select range selection (`multi+shift`) using the Shift key across all data tables.

### AI (LLM) Integration (v1.32.0)

Significant AI-powered features have been added:
- **MIB Browser**: Natural language search and AI-powered MIB object explanations.
- **Log Analysis**: AI explanations for NetFlow, Syslog, and SNMP Trap logs.
- **Report Summarization**: AI-driven summaries for periodic network reports.
- **Multi-Provider Support**: Supports Gemini, OpenAI, Claude, and Ollama.

### Network Report Function

A function has been added to visualize MAC addresses, IP addresses, and other information of devices connected to each port from the FDB (Forwarding Database) table information of network switches, allowing you to grasp the overall connection status of the network. This helps in identifying suspicious connections and fault locations.

![](./images/en/network_report.png)

### MIB Browser Enhancements

A filtering function has been added to the MIB tree, allowing you to quickly find the desired MIB information. You can search by OID, MIB name, description, and more. Also, the display of TimeTicks and MacAddress MIB values has been improved for better readability.

### Email Polling (IMAP/POP3) Added

New email polling supporting IMAP and POP3 protocols has been added. This enables monitoring of mail server operational status and mailboxes.

### Enhanced Address Information

The IP address and MAC address lists now display domain information and a risk assessment based on the IP address. This allows for a deeper understanding of the status of each device in the network and early detection of security risks.


## Map

The map screen has three large parts.

![](./images/en/map.png){: width="95%" }


| Screen | Contents |
| ---- | ---- |
| Toolbar | Switch the screen.|
| Map | This is the part that displays the composition of the network.|
| Event Log | Displays the latest 100 event logs.|



###  Light/dark mode switching

Click the 🌙 mark on the upper right to dark mode.I like dark mode.Probably the person who aims for a white hacker likes dark mode.There are only white hackers in the cat world.By Cat of the predecessor assistant.The current assistant cat seems to like both because the pattern is black and white.

![](./images/en/map_mode_switch.png){: width="95%" }


### Map menu

Right -click the location other than the node and drawing items on the map to display.

![](./images/en/map_menu.png)


| Menu | Operation |
| ---- | ---- |
| Add node | Add the node to the map manually.|
| Draw item | Add drawing items to the map.|
| New Network | Add network elements to the map.|
| Check all | Reconfirm the node that has occurred.|
| Discover | Displays the automatic discovery screen.|
| Import | Import map file from TWSNMP v4.x.|
| Export | Export map to Image (PNG, SVG, PDF), Draw.io, NetJSON (OpenWISP), PlantUML (nwdiag), or Data (JSON, CSV, Excel) formats.|
| Auto Connect | Automatically create lines using strict topology (LLDP/CDP/gNMI/SSH) or speculative inference (including FDB/Traceroute/AI).|
| Auto Layout | Optimize map layout automatically (Hierarchical, Cluster, Categorized, VLAN/Subnet Cluster) with line-crossing minimization and Undo.|
| Grid | Align the position of the node at the specified interval.|
| Background image | Set background image for the map.|
| Reload | Update the map to the latest state.|
| Edit mode | All drawing items are displayed regardless of the state of the map.|
| Node Info | Display additional information for nodes on the map.|



### Node menu
Right -click the node on the map to display it.

![](./images/en/map_node_menu.png)

| Menu | Operation |
| ---- | ---- |
| Report | Displays the report screen related to the node.|
| AI Diagnosis | Diagnose node status, related logs, and responses using AI (LLM).|
| PING | Displays the ping screen.|
| MIB Browser | Displays MIB browser.|
| gNMI Tool | Displays gNMI Tool.|
| Wake On Lan | Send Wake On Lan packet.|
| Edit | Displays the screen to edit the node settings.|
| Polling | Displays a polling list related to nodes.|
| ReCheck | Reconfirm the condition of the node by executing polling.|
| Copy | Create a node duplication.|
| Lock / Unlock Position | Pin the node coordinates so it is not moved by dragging or auto-layout.|
| Delete | Delete node.|


### Network node menu

Right-click a network node on the map to display this menu.

![](./images/en/map_network_node_menu.png)

| Menu | Operation |
| ---- | ---- |
| Report | Displays the network report screen.|
| ReCheck | Reconfirms polling related to the network node.|
| PING | Displays the ping screen.|
| MIB Browser | Displays MIB browser.|
| gNMI Tool | Displays gNMI Tool.|
| Find neighbor | Search and visualize target connections using SNMP (LLDP/CDP/FDB), gNMI, and SSH with phased progress and error diagnostic hints.|
| Edit | Displays the screen to edit network node settings.|
| Edit line | Edit network connection lines.|
| Lock / Unlock Position | Pin the network node coordinates so it is not moved by dragging or auto-layout.|
| Delete | Delete network node.|


### Line menu

Right-click a connection line on the map to display this menu (hovering over a line shows a tooltip with endpoint and polling details, and double-clicking opens the line editor).

![](./images/en/map_line_menu.png)

| Menu | Operation |
| ---- | ---- |
| Approve / Reject Speculative Line | Confirm or reject a pending speculative line created by Auto Connect (shown only for pending lines).|
| Edit Line | Open the line configuration editor.|
| Node 1 Polling Detail | Open the polling detail report for Node 1's endpoint monitor.|
| Node 2 Polling Detail | Open the polling detail report for Node 2's endpoint monitor.|
| Info Polling Detail | Open the polling detail report for the info polling monitor.|
| Correlation Analysis | Open pair correlation analysis between the two endpoint pollings.|
| Disconnect Line | Remove the connection line (requires confirmation).|


### Draw item menu
Right -click the drawing item on the map to display it.

![](./images/en/map_drawitem_menu.png)

| Menu | Operation |
| ---- | ---- |
| Edit | Displays the screen to edit the drawing item settings.|
| Copy | Create drawing items.|
| Delete| Delete drawing items.|


### Discover
Automatic discovery screen.

![](./images/en/map_discover.png)

| Items | Contents |
| ---- | ---- |
| Discovery Mode | Choose between **IP Range Scan** and **Seed Recursive Discovery**.|
| Start IP / End IP | (IP Range Scan) Start and end IP addresses to search.|
| Seed IPs / Max Hops / Max Nodes / Allowed CIDRs | (Seed Recursive Discovery) Comma-separated seed IPs, hop limit, max node count, and allowed CIDR ranges (RFC1918 when empty).|
| mDNS/SSDP/Traceroute Supplement | Supplement discovered nodes and routes with local service discovery and Traceroute.|
| Timeout / Retry | PING timeout and retry count during discovery.|
| Port scan | Perform a port scan on the found node.|
| add polling | Polling is automatically set on the found node.|
| Auto Line Connection / Auto Layout | Configure post-discovery auto-connection (Strict/Speculative) and auto-layout (Hierarchical, Cluster, Categorized, VLAN/Subnet Cluster).|
| <Start> | Start automatic discovery.|
| <Auto IP range> | Automatically set the search range from the PC IP address.|


#### Automatic discovery is being performed

The number of nodes you have executed or discovered is displayed.

![](./images/en/map_discover_automatic_discovery_is_being_performed.png)

#### Automatic discovery is being executed (with port scanning)

The number of nodes you have executed or discovered is displayed.When performing a port scan, the discovered server function is also displayed.

![](./images/en/map_discover_automatic_discovery_is_being_executed_with_port_scanning.png)


### Node editing

You can edit the node from the menu or button by selecting a node on the map screen or node list.

![](./images/en/map_edit_node.png)


| Items | Contents |
| ---- | ---- |
| Name | Node name.|
| IP address | Node IP address.|
| Address mode | IP address fixation (default), MAC address fixing, host name fixed.|
| Icon | It is an icon to be displayed.|
| Auto recheck | When it is returned, it will be automatically normal.|
| SNMP Settings (Enabled/Disabled) | Toggle SNMP per node and configure SNMP mode (v1/v2c/v3), Community, User, Password, and SNMP Port.|
| SSH Settings (Enabled/Disabled) | Toggle SSH polling and config collection independently with SSH User, SSH Password, and Public key (auto-set on first connection if blank).|
| gNMI Settings (Enabled/Disabled) | Toggle gNMI tool and topology collection independently with gNMI User, gNMI Password, gNMI Port, and Encoding.|
| URL | URL when accessing with browser etc.<br> It will be displayed on the right -click menu.<BR> You can specify multiple by separation of comma.|
| Description | Supplementary information is described.|

### Network editing & Device panel view

In the Network Editor (for switches, routers, etc.), you can configure **SNMP**, **SSH**, and **gNMI** independently and switch the map display mode between **Standard grid** and **Device panel**.

![](./images/en/map_edit_network.png)

In Device panel mode, port LEDs and connected link lines are rendered directly on built-in chassis definitions (**38 models across 12 vendors**: Yamaha, Cisco, Allied Telesis, Aruba, Buffalo, Fortinet, Juniper, MikroTik, NEC, TP-Link, Ubiquiti, Arista) or custom device images, with automatic model detection from SNMP (`sysDescr` / `ENTITY-MIB`).

![](./images/en/map_device_panel.png)


### Drawing item (rectangle, elliptical)

It is an edit screen of drawing item (rectangle, elliptical).


![](./images/en/map_drawitem_shape.png)


| Items | Contents |
| ---- | ---- |
| Type | It is a type of drawing item.You can only change it when you add it.|
| Width | The width of the drawing item.|
| Height | It is the height of the drawing item.|
| Color | It is the color of the drawing item.|
| Display condition | It is a state of the map that displays drawing items.|
| Magnification | The display rate of drawing items.|


### Drawing item (label)

It is the editing screen of the drawing item (label).

![](./images/en/map_drawitem_label.png)


| Items | Contents |
| ---- | ---- |
| Type | It is a type of drawing item.You can only change it when you add it.|
| Character size | Label character size.|
| Color | It is the color of the drawing item.|
| Display condition | It is a state of the map that displays drawing items.|
| Character string | It is a string to be displayed.|
| Magnification | The display rate of drawing items.|

### Drawing item (image)
It is the editing screen of drawing item (image).

![](./images/en/map_drawitem_image.png)


| Items | Contents |
| ---- | ---- |
| Type | It is a type of drawing item.You can only change it when you add it.|
| Width | It is the width of the image.|
| Height | It is the height of the image.|
| Display condition | It is a state of the map that displays drawing items.|
| Image | It is an image to be displayed.Select an image file with the <Select> button.|
| Magnification | The display rate of drawing items.|


### Drawing item (polling result)
It is the editing screen of drawing item (polling result: text).

![](./images/en/map_drawitem_polling.png)


| Items | Contents |
| ---- | ---- |
| Type | It is a type of drawing item.You can only change it when you add it.|
| Size | Character size.|
| Node | This is a node list for selecting polling.|
| Polling | Polling that displays results.|
| Variable name | The name of the variable displayed from the polling results.|
| Display format | Format when displaying.|
| Magnification | The display rate of drawing items.|

### Drawing item (polling result: gauge)
It is the editing screen of drawing item (polling result: gauge).It can be used to display % data.

![](./images/en/map_drawitem_gauge.png)


| Items | Contents |
| ---- | ---- |
| Type | It is a type of drawing item.You can only change it when you add it.|
| Size | Gauge size.|
| Node | This is a node list for selecting polling.|
| Polling | Polling that displays results.|
| Variable name | The name of the variable displayed from the polling results.|
| Gauge label | This is a character string displayed under the gauge.|
| Magnification | The display rate of drawing items.|

![](./images/en/map_drawitem_gauge_2.png)


### Line editing

To edit a line, hold the Shift key and select two nodes on the map, double-click an existing line, or right-click a line and select **Edit Line**.

![](./images/en/map_edit_line.png)


| Items | Contents |
| ---- | ---- |
| Node1 | This is the first node to connect the line.|
| Polling1 | This is the first node polling that determines the color on one side of the line.|
| Node2 | This is the second node to connect the line.|
| Polling2 | This is the second node polling that determines the color on one side of the line.|


| Items | Contents |
| ---- | ---- |
| Polling for information | Polling monitor to display dynamic values (traffic rate in bps, PING RTT/loss, counts, etc.) on the line. Options are prefixed with `[Node Name]`.|
| Information | Static memo label displayed on the line. When "Polling for information" is also configured, both are shown as `measurement (info)`.|
| Map Display Preview | Preview of how the line label will appear on the map.|
| Thickness of the line | It is the thickness of the line.|
| Port | Specify the port number used when displaying the panel.|

### PING

This is the screen to execute ping diagnostics. Four operation modes are available: Normal Ping, Smoke (jitter analysis), Traceroute, and MTR (real-time per-hop metrics).
To get location information, a GeoIP database file is required.

![](./images/en/map_ping.png)


| Items | Contents |
| ---- | ---- |
| Operation Mode | Select the execution mode (Normal Ping, Smoke, Traceroute, MTR). |
| IP address | The target IP address or hostname to run ping. |
| Count / Duration | Number of execution times for Normal Ping, or duration (1 min, 3 min, 5 min, 10 min, Continuous) for Smoke and MTR modes. |
| Size | Ping packet payload size.<br> Select "Inc Size" in Normal Ping to run pings with increasing packet size. |
| TTL | TTL value of ping packets (configurable in Normal Ping mode). |
| Result Graph | Time-series graph of ping response time and TTL values. |
| Results | Ping execution log results.<br> Timestamp, response time, size, Tx/Rx TTL, source IP, location. |
| Beep | Notify ping execution results with sound. |
| Start | Start ping in the selected mode. |
| Stop | Stop ping. |
| AI Explain | Send displayed charts and report data to AI (LLM) for automated diagnostic analysis. |
| Close | Close the ping window. |

#### MTR (My Traceroute)

Automatically discovers all router hops along the path to the target, and performs continuous ping sampling to each hop. Displays per-hop metrics (Sent, Avg, Best, Worst, StDev, Loss %) and a hop latency profile chart.

![](./images/en/map_ping_mtr.png)

##### MTR AI Explanation

Sends the MTR path metrics, hop-by-hop latency, and packet loss statistics to AI (LLM) for automated path diagnostics, problem locus identification, and actionable network troubleshooting advice.

![](./images/en/map_ping_mtr_ai.png)


#### Smokeping

Measures and visualizes latency variation (jitter), min/max/median response times, and packet loss intensity using high-frequency pings (200ms interval) with color gradient charts.

![](./images/en/map_ping_smokeping.png)


####  PING Histogram

It is a histogram of response time.

![](./images/en/map_ping_ping_histogram.png)


#### PING 3D analysis

The response time, size, and implementation date and time are displayed in 3D graphs.

![](./images/en/map_ping_ping_3d_analysis.png)


####  PING Line speed prediction

From the change in response time if the size is changed
This is a report that predicts the line speed.

![](./images/en/map_ping_ping_line_speed_prediction.png)


#### PING Route analysis

Display location information. It cannot be displayed without a GEOIP database.

![](./images/en/map_ping_ping_route_analysis.png)


### MIB browser

This is a screen to get MIB information of SNMP from the node.
It is necessary to set SNMP access information in the node setting.
If you want to use MIB other than built -in, save the MIB file to the extmibs of the data folder.

![](./images/en/map_mib_browser.png)


| Items | Contents |
| ---- | ---- |
| Object name | Specify the object name of the MIB you want to get.<br> You can choose from the MIB tree.Example: System |
|<MIB Tree> button|Displays the MIB tree for object selection. |
| History | It is the history of the object name obtained so far.You can select and get it again.|
| Results | Acquired MIB information.In the case of MIB in a table format, it is automatically displayed in a table format.|
|Copy|Click to copy the selected MIB to the board. |
|Polling|Create a poll from the selected MIB. |
|SET|Displays a dialog to perform SET on the selected MIB. |
|Scalar only|Display only objects with index 0. |
| Raw data | Displays the acquired MIB information without converting it.<BR> In the case of off, convert the time data to an easy -to -understand display.|
| Get | Get MIB information.|
|MIB Tree|Displays the acquired MIB information in a tree view. |
| CSV | Export the obtained MIB information of the CSV file.|
| Excel | Export the acquired MIB information of the Excel file.|


#### MIB tree

This is a screen for selecting the obtained MIB object name.
Open the tree and click the object name to see the explanation.
Double click to select.

![](./images/en/map_mib_browser_mib_tree.png)

#### Set dialog

This is the screen for executing SNMP Set. Specify the object name, type, and value and press the <SET> button.
Click to send a Set request.

![](./images/en/map_mib_browser_set_dialog.png)

### gNMI Tool

This is a screen to acquire management information from a node via gNMI.
You need to configure gNMI access in the node settings beforehand.

![](./images/en/gnmi_tool.png)

| Items | Contents |
| ---- | ---- |
| Target | Specify the IP:port to access with gNMI.|
| Encoding | Specify gNMI encoding (json | json_ietf).|
| Path | Specify the sensor path to retrieve.|
| History | History of paths acquired so far. Select to reload.|
| Shortcuts | Quick shortcut buttons (/interfaces, /system, /components, etc.) to set paths with a single click.|
| Result | Table list of acquired gNMI values.|
| Copy All | Copies the acquired results to the clipboard.|
| Polling | Create a polling monitor from the selected result.|
| Capabilities | Get gNMI capabilities and supported models of the target node.|
| YANG Info | Opens the YangModels GitHub repository in a browser.|
| Get | Execute GET under the specified path (can also be executed with Cmd/Ctrl + Enter).|
| CSV | Save the result to a CSV file.|
| Excel | Save the result to an Excel file.|


## Location Map screen

This is a screen that displays the node on the map.
Map data can be used in OpenStreetMap, which is used in location information services.
You can select by clicking the node.You can move by dragging.Multiple choices cannot be selected.

![](./images/en/loc_map.png)


| Items | Contents |
| ---- | ---- |
| Edit | Displays the screen of the selected node.|
| Polling | Displays the selected node polling.|
| Delete| Delete the selected node from the map screen.|
| Report | Displays the selected node report screen.|
| Initial display| Save the center and zoom level of the map.The next time you open the map screen, it will be in the same state.|
| Reload | Update the list of event logs to the latest state.|


### Add node to location map

Right -click where you want to place the node on the map and the dialog to add is displayed.You can add it by selecting a node.

![](./images/en/loc_map_loc_add_node.png)


## Node list
A list of nodes to be managed.

![](./images/en/node_list.png)

| Items | Contents |
| ---- | ---- |
| State | Node condition.<br> Severe, mild, precautions, return, normal, unknown.|
| Name | Node name.|
| IP address | Node IP address.|
| MAC address | Node MAC address.|
| Vendor | The name of the vendor corresponding to the MAC address.|
| Description | Supplementary information about nodes.|
| Edit | Edit node settings.|
| Polling | Displays a list of polling related to the selected node.|
| AI Diagnose | Comprehensive AI-powered (LLM) diagnosis of node status, related logs, and responses.|
| Report | Displays the selected node analysis report.|
| Delete| Delete the selected node.|
| Reconfirm | Reconfirm the polling of the selected node.|
| Remost confirmation | Reconfirm all nodes polling.|
| CSV | Export the node list to the CSV file.|
| Excel | Export the node list to the Excel file.|
| Reload | Update the node list to the latest state.|


### Node polling list

A list of polling related to nodes.

![](./images/en/node_list_node_polling_list.png)


| Items | Contents |
| ---- | ---- |
| State | Polling state.<br> Severe, mild, precautions, return, normal, unknown.|
| Name | Polling name.|
| Level | Pauling level.|
| Type | Polling type.<br> Ping, SNMP, TCP, Email(IMAP/POP3) etc. |
| Log | Log mode.|
| Last time | This is the last date and time when polling was implemented.|
| Add | Add polling to nodes.|
| Edit | Edit the selected polling.|
| Copy | Create a selected polling copy.|
| Report | Displays the selected polling analysis report.|
| Delete | Delete the selected polling.|
| Reload | Update the polling list to the latest state.|
| Close | Close the list of polling.|


### AI Diagnosis

Uses AI (LLM) to comprehensively analyze the selected node's current status, supported protocols, polling responses, and related logs (Syslog / SNMP Trap / ARP), automatically summarizing health status and diagnosing potential issues or troubleshooting steps.

![](./images/en/node_ai_diag.png)

| Items | Contents |
| ---- | ---- |
| Copy | Copy the AI diagnosis report content to the clipboard.|
| Export | Export the AI diagnosis report content to a text file.|
| Re-Diagnose | Re-run the AI diagnosis using the latest node status and log data.|
| Close | Close the AI diagnosis dialog.|


### Basic information report
Basic information about nodes.

![](./images/en/node_list_basic_report.png)


### Memo

Memo about the node.

![](./images/en/node_list_memo.png)


### Downtime & SLA

An aggregate report analyzing overall node SLA (Availability %), total incidents count (with ongoing status), MTTR (Mean Time To Recovery), and max/total downtime based on the node's polling failure and recovery logs.
Displays a dual-axis ranking chart of downtime (min) and SLA (%) per polling item on the left, alongside a detailed breakdown table on the right. Clicking `[AI Explain]` in the footer generates AI-powered availability analysis and operational recommendations.

![](./images/en/node_list_downtime.png)


### node event log
This is an event log related to the node.

![](./images/en/node_list_node_eventlog.png)


### Panel

Displays the appearance of the node.Displays the port from the acquisition of the interface mib by SNMP or the line connection information.The <physical port> switch can only be displayed on the physical port.Rotate the panel display with the <rotation> switch.

![](./images/en/node_list_panel.png)


### Host information
Displays the information of the host resource mib of SNMP.If it is not compatible with the host resource MIB, it cannot be displayed.

![](./images/en/node_list_host_information.png)


### Storage

Displays the storage information of SNMP host resource mib.When you select, the addition button of the polling will be displayed.If it is not compatible with the host resource MIB, it cannot be displayed.

![](./images/en/node_list_storage.png)


### Device

Displays the device information of the SNMP host resource MIB.If it is not compatible with the host resource MIB, it cannot be displayed.

![](./images/en/node_list_device.png)


### File System

Displays File System, information on SNMP host sources MIB.If it is not compatible with the host resource MIB, it cannot be displayed.

![](./images/en/node_list_file_system.png)


### Process

Displays the process information of SNMP host resource mib.When you select, the addition button of the polling will be displayed.If it is not compatible with the host resource MIB, it cannot be displayed.


![](./images/en/node_list_process.png)


## Polling list

A list of polling to be managed.

![](./images/en/polling_list.png)

---
| Items | Contents |
| ---- | ---- |
| State | Polling state.<br> Severe, mild, precautions, return, normal, unknown.|
| Node name | Node related to polling.|
| Name | Polling name.|
| Level | Pauling disability level.|
| Type | Polling type.|
| Log | Polling log mode.|
| Final confirmation | Polling final confirmation date and time.|
| Add | Add polling.|
| Edit | Edit the selected polling.|
| Copy | Copy the selected polling.|
| Export | Export the selected polling settings.|
| Report | Displays the selected polling analysis report.|
| Find Correlations | (When 1 polling is selected) Opens the correlation analysis modal in discovery mode.|
| Correlation | (When 2 pollings are selected) Opens the correlation analysis modal in pair comparison mode.|
| Delete logs| Delete the selected polling logs.|
| Delete| Delete the selected polling.|
| CSV | Export the polling list to the CSV file.|
| Excel | Export the polling list to the Excel file.|
| Reload | Update the polling list to the latest state.|


### Polling template selection

This is the selection screen of the template displayed when adding polling.

![](./images/en/polling_list_polling_template_selection.png)


| Items | Contents |
| ---- | ---- |
| ID | Template number.|
| Name | Polling name.|
| Type | Polling type.<br> Ping, SNMP, TCP, Email(IMAP/POP3) etc. |
| Mode | Polling mode.|
| Description | Polling explanation.|
| Template file | Import polling from template file|
| Add | Select polling.|
| Cancel | Polling Closes.|


### AI Polling Setting Assistant

An assistant feature that leverages AI (LLM) to automatically generate optimal polling types, threshold parameters, evaluation JavaScript scripts, and setup advice from natural language prompts or received log messages.

#### Natural Language Prompting
![](./images/en/polling_assist_modal.png)

#### Creating Polling from Received Logs (Syslog/TRAP)
![](./images/en/syslog_polling_ai.png)

| Items | Contents |
| ---- | ---- |
| Monitoring Goal / Intent | Enter desired monitoring details or alert conditions in natural language.|
| Quick Examples | One-tap input for common monitoring scenarios (Ping Latency, HTTP/HTTPS, Syslog Error, etc.).|
| Analyze Best Settings with AI | Send request to AI (LLM) based on the instructions to analyze and generate optimal settings.|
| Setting preview | Preview of the generated polling type, evaluation script, polling interval, and status level.|
| AI Assistant Advice | Detailed explanation and guidance from AI regarding the generated configuration logic.|
| Apply Settings to Editor | Apply the AI-generated settings directly to the polling configuration/edit screen.|
| Close | Close the AI polling setting assistant dialog.|


### Basic information

Basic information about polling.

![](./images/en/polling_list_basic_information.png)


### Downtime & SLA

Calculates and displays overall SLA (Availability %), total incidents count (with ongoing status), MTTR (Mean Time To Recovery), and max/total downtime based on polling logs.
Displays an incident timeline bar chart on the left, alongside a detailed breakdown table on the right. Only displayed when log mode is enabled.

![](./images/en/polling_report_downtime.png)


### Polling log

This is a log of the polling result.It is displayed only when the log mode is not output.

![](./images/en/polling_list_polling_log.png)


### Time chart

In the log of the polling result, the numerical data is displayed in a chronological graph.The displayed items can be selected at the top of the graph.It is displayed only when the log mode is not output.

![](./images/en/polling_list_time_chart.png)


### Histogram

The numerical data in the log of the polling result is displayed on the histogram.The displayed items can be selected at the top of the graph.It is displayed only when the log mode is not output.

![](./images/en/polling_list_histogram.png)


### QQ Plot

Displays a Quantile-Quantile (Q-Q) plot to evaluate whether the numerical data in the polling logs follows a theoretical normal distribution, plotting sample quantiles against theoretical quantiles along with the fitted line and estimated parameters ($\mu$ and $\sigma$). It is displayed only when the log mode is not output.

![](./images/en/polling_list_qq_plot.png)


### AI analysis

This is the result of AI analysis of numerical data in the log of the polling results.It is displayed only when the log mode is set to AI analysis and sufficient data is obtained.

![](./images/en/polling_list_ai.png)


### Polling editing

Polling edit can be displayed by clicking the button on the polling list. The AI Assist feature is available when adding or editing a polling monitor.

![](./images/en/polling_list_edit_polling.png)


| Items | Contents |
| ---- | ---- |
| Name | Polling name.|
| Level | Pauling disability level.|
| Type | Polling type.<br> Ping, SNMP, TCP, STUN, Email(IMAP/POP3) etc. |
| Mode | Operation mode dynamically populated based on the selected polling type.|
| Log mode | How to save the polling result log ("None", "Always", "On change", "Anomaly").|
| Parameter | Contextual configuration parameters with dynamic examples and guides.|
| Filter | Polling type and filter condition that depends on mode.|
| Extract pattern | This is a GROK pattern that depends on the type of polling and the mode.Use when extracting data from logs.|
| Script | Java Script that determines disability and calculates variables.|
| Polling interval | Polling interval.|
| Timeout | Timeout at the time of polling.|
| Retry | This is the number of retry times when polling.|
|Failure Action|Sets the action when a failure occurs.|
|Return action|Sets the action when returning from an error.|
|AI Assist|Generates and suggests monitoring methods, parameters, and scripts using AI (LLM) based on prompt requests.|

## Address list

This is a list of IP address found by TWSNMP.Only the IP address in the same segment found in the ARP watch function is displayed.You can detect duplicate and the change in the address.

![](./images/en/address_list.png)


| Items | Contents |
| ---- | ---- |
| State | It is the state of the address.(Normal, duplicate, IP change, Mac change.) |
| Address | IP address.|
| MAC address | MAC address.|
| Node name | The name of the node registered on the map as a management target.|
| Vendor | The name of the vendor corresponding to the MAC address.|
| Final change | This is the last change date and time.|
| Add node | Add the selected IP address to the map.It is displayed only when it is not registered.|
| Delete| Delete the selected IP address.|
| Report | Display the address list report.|
| AI Explanation | Sends current tab data to AI (LLM) for subnet allocation efficiency, IP conflict risk analysis, and recommendations (only visible when AI integration is enabled).|
| STUN | Open the STUN dialog to query external public IP, mapped port, reverse DNS, local address, RTT, and GeoIP via STUN servers (IPv4/IPv6, copy/maps/VirusTotal links).|
| clear| Clear all address lists.|
| CSV | Export the address list to the CSV file.|
| Excel | Export the address list to the Excel file.|
| Reload | Update the address list to the latest state.|


### IP Address Usage Status (IPAM)

A comprehensive report to visualize and analyze IP address pool utilization across configured subnets.
The top section displays address space KPI summaries (Target Range Count, Total Pool Addresses, Active IP Count, Average Usage Rate). The middle section features a normalized 100-bucket "Subnet Relative Utilization Density Heatmap (0%–100%)" and a managed subnet range table.
The bottom section provides detailed host allocation maps, supporting hierarchical drill-downs from /24 subnet blocks into individual host statuses (1–254) for wide-area networks, as well as real-time inline search and highlighting by hostname, IP address, or MAC address.

![](./images/en/address_list_ip_address_usage_status.png)


### Relationship between IP and MAC address (force model)

This is a report that shows the relationship between IP address and MAC address with an force model.The normal address is one -on -one for the IP address and the MAC address.You can detect MAC addresses using the same IP address on multiple Macs or having multiple IP addresses.

![](./images/en/address_list_relationship_between_ip_and_mac_address_force_model.png)

### Relationship between IP and MAC address (circular model)
This is a report that shows the relationship between IP address and MAC address with a circular model.The normal address is one -on -one for the IP address and the MAC address.You can detect MAC addresses with the same IP address on multiple Macs or have multiple IP addresses.

![](./images/en/address_list_relationship_between_ip_and_mac_address_circular_model.png)


### STUN Global IP Information

Inspects and verifies the external public global IP address, mapped port, reverse DNS hostname, local source address, round trip time (RTT), and GeoIP location using STUN servers (RFC 5389 / RFC 3489 compliant). Supports IPv4 and IPv6 protocols, copying information to clipboard, and direct links to Google Maps and VirusTotal.

![](./images/en/address_stun.png)


| Items | Contents |
| ---- | ---- |
| STUN Server | Address of the STUN server to query (default: `stun.cloudflare.com:3478`). |
| Protocol | Communication protocol (`IPv4 (UDP)` or `IPv6 (UDP)`). |
| Timeout (sec) | Query timeout in seconds. |
| Fetch | Query the STUN server and fetch current global IP information. |
| Copy | Copy the retrieved global IP information table to the clipboard. |
| Close | Close the STUN Global IP Information dialog. |

### Address Analysis

This screen displays detailed information on IP addresses, MAC addresses, and domain names.
It can be displayed from the address list or log lists (Syslog, NetFlow, etc.).
You can also enter a domain name to investigate.
The displayed information can be copied to the clipboard with the Copy button.

| Item | Contents |
| ---- | ---- |
| State | Information level (severity). |
| Name | Information item name. |
| Value | Information value. |

## Server certificate list

A list of server certificates to monitor from TWSNMP.

![](./images/en/cert_list.png)

|Item|Content|
|----|---|
|>|Expand the server certificate details.|
|Status|Status certificate state.|
|Target|The IP address or host name of the server.|
|Port number|The port number to monitor.|
|Subject|This is the certificate content of the server certificate.Host name, etc. |
|Issuer|Issuer of the server certificate.|
|Start|The start date and time for the server certificate expiration date.|
|End|The end date and time of the server certificate expiration date.|
|Last Confirmation|The end date and time of the server certificate expiration date.|

|Button|Content|
|----|---|
|Add|Add monitored targets.|
|Edit|Edit the selected monitored object.|
|Delete|Deletes the selected monitored object.|
|AI Explain|Sends all server certificate data (including normal, expiring soon, and error status) to AI (LLM) to analyze operational status, risks, and recommended actions for certificate renewal or configuration fixes (displayed only when AI integration is enabled).|
|Update|Refresh the list to the latest state.|


### Edit to monitor

This is the editing screen to be monitored.

![](./images/en/cert_list_edit_to_monitor.png)

Specify an IP address or host name or IP address for the target.
For port, specify the number of the port you monitored.

## PKI CA construction

This is the screen before building a CA for the PKI function.

![](./images/en/pki.png)


|Item|Content|
|----|---|
|Name|This is the name of the CA.I'll try to use the Subject of the CA certificate.|
|DNS name|Specify the CDP of the certificate to be issued, the OCSP address, the host name and IP address to be used for SANs for the certificate of the ACME server, separated by commas.|
|ACME URL|This is the basic URL for the ACME server.Blanks will be automatically set from the host name.|
|OCSP/SCEP Server URL|This is the basic URL for the CRL/OCSP/SCEP Server.Blanks will be automatically set from the host name.|
|CA key type|Specify the CA key type.|
|CA certificate duration|Specify the number of years the certificate is valid.|
|CRL Update Interval|Specify the CRL update interval in hours.|
|Certificate Period|Specify the period of the certificate to be issued in hours.|
|CRL/OCSP/SCEP server port number|Specify the HTTP server port number.Cannot be changed later.|
|ACME Server Port Number|Specify the ACME Server Port Number.Cannot be changed later.|

### Certificate list

After the CA is built, the certificate list screen will be displayed.You can check the issued certificate.

![](./images/en/pki_certificate_list.png)


|Item|Content|
|----|---|
|Status|Certificate status.|
|Type|Certificate type.|
|ID|Certificate serial number.|
|Subject|A Subject for the certificate.|
|Node|The node where the certificate was obtained.|
|Created|The start date and time of the certificate period.|
|Expire|The end date and time of the certificate period.|
|Revoked|The date and time the certificate was revoked.|
|Create CSR|Displays the screen for creating a certificate request (CSR).|
|Certificate creation|Read the CSR and issue the certificate.|
|CA Initialization|Destroy CA.|
|Server Control|Displays the server control screen.|
|Renew|Update the certificate list.|
|Revokes|Revokes the selected certificate.|
|Export|Saves the selected certificate to a file.|



#### Create CSR

This is the screen for creating a certificate request (CSR).

![](./images/en/pki_certificate_list_create_csr.png)


|Item|Content|
|----|---|
|Key type|Specifies the key type for CSR.|
|Name|Specifies the value for CN.|
|SANs|Subject Alt Names are specified, separated by commas.|
|Organization name|Specify the organization name.It's OK to leave blank.|
|Organization Unit|Specify an organizational unit.It's OK to leave blank.|
|Country code|Specify the country code.It's OK to leave blank.|
|State/Province name|Specify the state or prefecture name.It's OK to leave blank.|
|City name|Specify the city name.It's OK to leave blank.|


### Server Control

This is a screen that controls the operation of the PKI server.

![](./images/en/pki_server_control.png)


|Item|Content|
|----|---|
|ACME/EST Server|Start the ACME and EST (RFC 7030) servers.|
|CRL/OCSP/SCEP Server|Start the CRL/OCSP/SCEP server.|
|ACME Server Basic URL|Specifies the basic URL that the ACME server responds to.|
|CRL Update Interval|Specify the CRL update interval in hours.|
|Certificate Period|Specify the period of the certificate to be issued in hours.|

## Event Log

This is the event log screen.At the top, there is a graph showing the number of logs in chronological order.

![](./images/en/eventlog.png)

| Items | Contents |
| ---- | ---- |
| Level | Log level.There is severe, mild, attention, return, and information.|
| Date and time | The date and time of the log is recorded.|
| Type | Log type. Polling, System, Oprate, User, ArpWatch, |
| Related node | Name of node related to logs.<br> The blank means that there is no related node.|
| Event | This is an event that occurred.|
| AI Investigation | Automatically analyzes and investigates the root cause and suggested measures for selected event logs using AI (LLM).|
| Filter | Specify the search conditions and display the log.|
| Delete all logs | Delete all event logs.|
| Report | Displays the event log analysis report.|
| CSV | Export the event log to the CSV file.|
| Excel | Export the event log to the Excel file.|
| Reload | Update the list of event logs to the latest state.|


### AI Investigation

Uses AI (LLM) to automatically analyze the root cause of recorded system events and warning logs, timeline event transitions, and recommended troubleshooting steps.

![](./images/en/eventlog_ai.png)

| Items | Contents |
| ---- | ---- |
| Copy | Copy the investigation report content to the clipboard.|
| Export | Export the investigation report content to a text file.|
| Re-Analyze | Re-run the AI cause investigation using the latest event log data.|
| Close | Close the AI investigation dialog.|


### Event log filter

This is a dialog that specifies the search conditions for the event log.

![](./images/en/eventlog_event_log_filter.png)

| Items | Contents |
| ---- | ---- |
| Level | Log level.All, there are more attention, more than severe, mild.|
| Type | Log type. Polling, System, Oprate, User, ArpWatch, |
| Related node | Search by node name related to the log.|
| Event | Search by the string of the event that occurred.|


> The string can be searched by regular expression.

### Event log downtime & SLA

An aggregate report analyzing overall SLA (Availability %), total incidents count, MTTR (Mean Time To Recovery), max/total downtime, and node-by-node SLA/downtime ranking chart and detail table based on polling failure and repair events.

![](./images/en/eventlog_downtime_sla.png)

### Event log count by state

This is a report of the number of event logs by state (level).

![](./images/en/eventlog_event_log_count_by_state.png)

### Event log Heatmap

This is a report of the number of cases of each event log on the heat map.

![](./images/en/eventlog_event_log_heatmap.png)

### Event log count by node

This is a report of the number of event logs by node.

![](./images/en/eventlog_event_log_count_by_node.png)

### Operating rate

This is a report that uses a chronological graph of the value of the operating rate (OPRATE) in the event log.

![](./images/en/eventlog_operating_rate.png)

### ARP watch

This is a report of the value of the address usage rate (ARPWATCH) in the event log as a chronological graph.

![](./images/en/eventlog_arp_watch.png)

### AI Explanation

Sends current event log reports and display data to AI (LLM) for automated system health diagnostics, top problem node breakdown, and remediation advice (only visible when AI integration is enabled).

## Syslog

Syslog screen.At the top, there is a graph showing the number of logs in chronological order.

![](./images/en/syslog.png)

| Items | Contents |
| ---- | ---- |
| Level | Syslog level.There is severe, High,Low, Warn, and information.|
| Date and time | It is the date and time when I received syslog.|
| Host | SYSLOG source host.|
| Type | Syslog Facility and priority string.|
| Tags | Syslog tag.Process and process ID.|
| Message | Syslog message.|
| Polling | Register the polling from the selected syslog.|
| Filter | Specify the search conditions and display syslog.|
| Delete all logs | Delete all syslogs.|
| Report | Displays Syslog analysis reports.|
| Export CSV | syslog to CSV file.|
| Excel | EXCEL file is exported to syslog.|
| Reload | Update the list of syslog to the latest state.|

### Syslog Filter

This is a dialog that specifies the search conditions for syslog.

![](./images/en/syslog_syslog_filter.png)

| Items | Contents |
| ---- | ---- |
| Level | Syslog level.<BR> All, more than information, more than caution, mild or higher, more severe.|
| Host | It is the source host.|
| Tags | The value of the syslog tag.|
| Message | Syslog message.|

> Host,Tag,Message can be searched in regular expressions.

### Syslog count by state

This is a report of the number of syslogs by state.

![](./images/en/syslog_syslog_count_by_state.png)

### Syslog Heatmap

This is a report of the number of cases of syslog on the heat map.

![](./images/en/syslog_syslog_heatmap.png)


### Normalization Analysis

This is a report that normalizes syslog and aggregates it.
It counts numbers, IP addresses, email addresses, etc. with common characters.

![](./images/en/syslog_normalization_analysis.png)

### Syslog count by host

This is a report of the number of syslogs by the source host.

![](./images/en/syslog_syslog_count_by_host.png)


### Syslog count by host (3D)

This is a report displayed in three -dimensional graphs of Syslog, source host, priority, and time.

![](./images/en/syslog_syslog_count_by_host_3d.png)


### Syslog FFT

This is a report that analyzes Syslog for each host and analyzes the number of receiving cases.

![](./images/en/syslog_syslog_fft.png)

### AI Explanation

Sends current Syslog reports, severity distributions, and top sender host metrics to AI (LLM) for log spike analysis, anomaly explanation, and actionable remediation steps (only visible when AI integration is enabled).


## SNMP TRAP

SNMP Trap log screen.At the top, there is a graph showing the number of logs in chronological order.

![](./images/en/trap.png)


| Items | Contents |
| ---- | ---- |
| Date and time | This is the date and time of receiving SNMP Trap.|
| Sending source | SNMP Trap's source host.|
| Type | SNMP Trap type.|
| Variables | Variables attached to SNMP Trap.|
| Polling | Register the polling from the selected SNMP Trap.|
| Filter | Specify the search conditions and display SNMP Trap.|
| Delete all logs | Delete all syslogs.|
| Report | Displays the analysis report of SNMP Trap.|
| CSV | Sport the SNMP Trap to the CSV file.|
| Excel | Export SNMP Trap to Excel file.|
| Reload | Update the SNMP Trap list to the latest state.|


### SNMP TRAP Filter

This is a dialog that specifies the search conditions for SNMP Trap.

![](./images/en/trap_snmp_trap_filter.png)

| Items | Contents |
| ---- | ---- |
| Sending source | It is the source host.|
| Type | SNMP Trap type.|

> Character strings can be searched in regular expressions.

### SNMP TRAP count by TRAP type

This is a report of the number of SNMP traps by type.

![](./images/en/trap_snmp_trap_count_by_trap_type.png)


### SNMP TRAP  Heatmap

This is a report of the number of cases of SNMP TRAP on the heat map.

![](./images/en/trap_snmp_trap_heatmap.png)


### SNMP TRAP count by host

This is a report of the number of SNMP Trap receiving cases by source host.

![](./images/en/trap_snmp_trap_count_by_host.png)


### SNMP TRAP send source and type (3D)

This is a report displayed in the source host, type, and three -dimensional graph of the SNMP Trap receiving log.

![](./images/en/trap_snmp_trap_send_source_and_type_3d.png)

### AI Explanation

Sends current SNMP Trap report entries to AI (LLM) for trap frequency analysis, affected equipment identification, and remediation guidance (only visible when AI integration is enabled).


### NetFlow

This is the analysis screen of Netflow.

![](./images/en/trap_netflow.png)

#### Explanation of table items

| Items | Contents |
| ---- | ---- |
| Date and time | The date and time of receiving Netflow.|
| Sending source | It is the source IP.|
| Port | It is the port number of the source.|
| Location | It is the source of the source.GEOIP DB is required.|
| Address | IP for the destination.|
| Port | The destination port number.|
| Location | It is the destination position.GEOIP DB is required.|
| Protocol | Protocol such as TCP/UDP/ICMP.|
| TCP flag | TCP flag.|
| Packet | The number of sending packets.|
| Byte | The number of sending bytes.|
| Period | Flow communication time.|


#### Button

| Items | Contents |
| ---- | ---- |
| Filter | Specify the search conditions and display Netflow.|
| Delete all logs | Delete all Netflow.|
| Copy | Copy the selected log.|
| Report | Displays Netflow analysis reports.|
| CSV | Export Netflow to CSV file.|
| Excel | Export Netflow to Excel file.|
| Update | Update the Netflow list to the latest state.|


#### Filter item

It is a filter for netflow search.

![](./images/en/trap_netflow_filter_item.png)

| Items | Contents |
| ---- | ---- |
| Start date and time | Specify the date and time of the search start.|
| End date and time | Specify the date and time of the search termination.|
| Simple mode | Mode to apply IP, port, and position in both directions.|
| IP | In the case of simple mode, specify the source and destination IP.|
| Port | In the case of simple mode, specify the source and destination port.|
| Location | Specify the source and destination position in the case of simple mode.|
| Sending source IP | Specify the source IP.|
| Port | Specify the source port.|
| Location | Specify the source position.|
| Destination IP | Specify the destination IP.|
| Port | Specify the destination port.|
| Location | Specify the destination position.|
| Protocol | Specify the protocol name.|
| TCP flag | Specify the TCP flag.|

#### Netflow report

![](./images/en/netflow_report.png)

| Report name | Contents |
| ---- | ---- |
| Heat Map | Heat map by time zone of Netflow's receiving number.|
| Histogram | Histgram of numerical data.|
| Traffic | This is a time -series graph of traffic.|
| TOP List | This is a ranking report for each item.|
| TOP list (3D) | Ranking reports for each item are displayed in 3D graphs.|
| IP Pair Flow | The combination of communication is displayed in a graph.|
| FFT Analysis | Analyzing the communication cycle with FFT.|
| FFT Analysis (3D) | Analyze the communication cycle with FFT and display it on the 3D graph.|
| Map | Display the position of the IP address on the map.|
| AI Explanation | Sends current NetFlow data to AI (LLM) for traffic volume, top communicating pairs, bandwidth analysis, and traffic anomaly explanations (only visible when AI integration is enabled).|


#### sFlow

This is the analysis screen of sFLOW.

![](./images/en/trap_netflow_sflow.png)

##### Flow sample

| Items | Contents |
| ---- | ---- |
| Date and time | It is the date and time when the SFLOW sample received.|
| Sending source | It is the source IP.|
| Port | It is the port number of the source.|
| Location | It is the source of the source.GEOIP DB is required.|
| Mac | This is the MAC address of the source.|
| Address | IP for the destination.|
| Port | The destination port number.|
| Location | It is the destination position.GEOIP DB is required.|
| Mac | This is the destination MAC address.|
| Protocol | Protocol such as TCP/UDP/ICMP.|
| TCP flag | TCP flag.|
| Byte | The number of sending bytes.|

#### Description of button

| Items | Contents |
| ---- | ---- |
| Counter | Switch between flow samples and counter samples.|
| Filter | Specify the search conditions and display sFlow.|
| Delete all logs| Delete all sFlow.|
| Copy | Copy the selected log.|
| Report | Displays SFLOW analysis reports.|
| CSV | Export sFlow to CSV file.|
| Excel | Export SFLOW to Excel file.|
| Update | Update the SFLOW log to the latest state.|

#### Flow sample filter item

| Items | Contents |
| ---- | ---- |
| Start date and time | Specify the date and time of the search start.|
| End date and time | Specify the date and time of the search termination.|
| Simple mode | Mode to apply IP, port, and position in both directions.|
| IP | In the case of simple mode, specify the source and destination IP.|
| Port | In the case of simple mode, specify the source and destination port.|
| Location | Specify the source and destination position in the case of simple mode.|
| Sending source IP | Specify the source IP.|
| Port | Specify the source port.|
| Location | Specify the source position.|
| Destination IP | Specify the destination IP.|
| Port | Specify the destination port.|
| Location | Specify the destination position.|
| Protocol | Specify the protocol name.|
| TCP flag | Specify the TCP flag.|

> Strings can be searched using regular expressions.

##### Counter sample

| Items | Contents |
| ---- | ---- |
| Date and time | It is the date and time when the SFLOW sample received.|
| Sending source | It is the source IP.|
| Type | The type of counter sample.(I/F, CPU, Memory, Disk, Netowk) |
| Data | Data of counter sample.|

#### Counter sample filter item

| Items | Contents |
| ---- | ---- |
| Start date and time | Specify the date and time of the search start.|
| End date and time | Specify the date and time of the search termination.|
| Submit | Specify the source.|
| Type | Specify the type of counter sample.|

> The character string can be searched by regular expression.

#### Flow sample report

![](./images/en/sflow_report.png)

| Report name | Contents |
| ---- | ---- |
| Heat map | Heat map showing the number of log time.|
| Communications | This is a time -series graph of communication volume.|
| TOP List | This is a ranking report for each item.|
| TOP list (3D) | Ranking reports for each item are displayed in 3D graphs.|
| IP Pair Flow | The combination of communication is displayed in a graph.|
| FFT Analysis | Analyzing the communication cycle with FFT.|
| FFT Analysis (3D) | Analyze the communication cycle with FFT and display it on the 3D graph.|
| Map | Display the position of the IP address on the map.|
| AI Explanation | Sends current sFlow sample data to AI (LLM) for flow traffic analysis, heavy talker identification, and anomaly explanations (only visible when AI integration is enabled).|

#### Counter sample report

![](./images/en/sflow_counter_report.png)

| Report name | Contents |
| ---- | ---- |
| Heat map | Heat map showing the number of log time.|
| I/F BPS | This is a time -series graph of the communication volume (Bytes/Sec) obtained from I/F sample.|
| I/F PPS | This is a time -series graph of the communication volume (Packets/Sec) obtained from I/F sample.|
| CPU | CPU usage rate and load time series graph acquired from CPU sample.|
| Memory | Memory is a graph of memory usage and available capacity obtained from a sample.|
| DISK | This is a graph of disk usage and access amount acquired from Disk sample.|
| Network | Network is a graph of network usage obtained from sample.|
| AI Explanation | Sends current sFlow counter data to AI (LLM) for port traffic load analysis, interface error diagnostics, and bottleneck detection (only visible when AI integration is enabled).|


## ARP warch log

ARP watch log screen.
At the top, there is a graph showing the number of logs in chronological order.

![](./images/en/arp.png)

| Items | Contents |
| ---- | ---- |
| State | Log status.Either new or change.|
| Date and time | The date and time of the log.|
| IP address | IP address to log.|
| Node | The name of the node registered on the map.|
| New MAC | New discovery or MAC address after change.|
| New vendor | The vendor name of the new MAC address.|
| Old MAC | MAC address before change.|
| Old vendor | This vendor name of the old MAC address.|
| Report | Displays the ARP watch log analysis report.|
| CSV | Export the ARP watch log to the CSV file.|
| Excel | Export the ARP watch log to the Excel file.|
| Reload | Update the list of ARP watch logs to the latest state.|


### ARP watch log count by IP address

This is a report of the number of logs by IP address.The IP address with many changes is obvious at a glance.

![](./images/en/arp_arp_watch_log_count_by_ip_address.png)


### ARP watch log count by IP address (3D)

This is a report of ARP watch logs from both IP addresses and time series.The time of new discoveries and changes is obvious at a glance.

![](./images/en/arp_arp_watch_log_count_by_ip_address_3d.png)

### AI Explanation

Sends current ARP watch log entries to AI (LLM) for automated MAC address change analysis, potential spoofing risk evaluation, and recommendations (only visible when AI integration is enabled).


## OpenTelemetry

This is the OpenTelemetry Collector screen.
Toggle in the Metrics, Traces, and Logs tabs.

### metric

A list of received metrics.

![](./images/en/otel_metric.png)

|Item|Content|
|----|---|
|Source Host|The source host for the metric.|
|Service|Name of the service associated with the metric.|
|Scope|Name of the scope associated with the metric.|
|Name|Name of the metric.|
|Type|Metric type.|
|Number of times|The number of times the metric is received.|
|First time|The date and time when the metric was first received.|
|Last|The date and time when the metric was last received.|

#### Metric (button)

|Item|Content|
|----|---|
|Report|View a graph for the selected metric.|
|<span style="color: red;">Delete all logs</span>|Delete all data from OpenTelemetry.|
|Update|Update information.|

#### Time Chart

Select a metric and click the Report button to display the time chart.

![](./images/en/otel_metric_time_chart.png)

#### histogram

If the metric is a histogram, selecting a row in the table displays the histogram for that time.
![](./images/en/otel_3.png)


### trace

This is the screen for the received trace.At the top there is a graph showing the start time, processing time, and number of spans of traces.

![](./images/en/otel_trace.png)

|Item|Content|
|----|---|
|Start date and time|The start date and time for the trace.|
|End Date and Time|The end date and time of the trace.|
|Time|Tracing processing time.|
|Trace ID|The ID that identifies the trace.|
|Source Host|The source host for the trace.|
|Service|The service name associated with the trace.|
|Span|The number of Spans in the trace.|
|Scope|Related scope for traces.|

#### Trace (button)

|Item|Content|
|----|---|
|Report|View the graph for the selected trace.|
|DAG|Views relationships between services from traces for the selected time range.|
|Time Range|Specifies the time range for the trace.|
|<span style="color: red;">Delete all logs</span>|Delete all data from OpenTelemetry.|
|Update|Update information.|

#### DAG

Graphically displays relationships between services from traces in the selected time range.

![](./images/en/otel_dag.png)

#### Timeline

Displays a graphical view of the selected Torres timeline.

![](./images/en/otel_5.png)


### log

This is a screen to search for the received OpenTelemetry logs from syslog.
At the top, you will see a graph by log level.

![](./images/en/otel_6.png)

|Item|Content|
|----|---|
|Level|Syslog level.<br>Severe, mild, warnings and information.|
|Date and Time|The date and time when Syslog was received.|
|Host|The source host for Syslog.|
|Type|Stand for syslog facility and priority.|
|Tag|Syslog tag.Process and process ID etc.|
|Message|Syslog message.|

#### Log (button)

|Item|Content|
|----|---|
|<span style="color: red;">Delete all logs</span>|Delete all data from OpenTelemetry.I won't delete syslog.|
|Update|Update information.|

### OpenTelemetry Settings

The OpenTelemetry-related settings in the map settings are in the yellow box.

![](./images/en/otel_opentelemetry.png)

|Item|Content|
|----|---|
|Retention Time|Specifies the time to save metrics and traces.|
|Source|Limits the source IP.There are no limits to blank spaces.|
|Switch|Turns ON/OFF reception.|

### Startup parameters

```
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
```

You can change the port number.
Specify the certificate and private key for otelCert and otelKey and enter TLS mode.
If you specify the certificate of the CA that issued the client certificate to otelCA, it will enter mTLS mode.

## MQTT

This is a list of received MQTT topics. Click the expand icon (▶) at the beginning of a topic row to expand and view the latest received payload data (formatted as JSON, TEXT, or HEX).

![](./images/en/mqtt.png)

|Item|Contents|
|----|----|
|Status|Reception status. If you haven't received it for more than a day, it's a warning, and if you haven't received it for more than 7 days, it's a mild condition. Everything else is normal. |
|Client ID|The client ID of the sender. |
|Topic|Received topic name. Click to expand and view the latest received data.|
|Number of times|Number of times the topic was received. |
|Number of Bytes|Number of bytes received by the topic. |
|First|The date and time the topic was first received. |
|Last Checked|The date and time the topic was last received. |

### MQTT(button)

|Item|Contents|
|----|----|
|Select All|Select all topics in the list.|
|Deselect All|Deselect all selected topics.|
|Make Polling|Create a polling task to monitor the selected MQTT topic.|
|Copy Topic|Copy the selected topic name to the clipboard.|
|<span style="color: red;">Delete</span>|Delete the selected MQTT data. |
|<span style="color: red;">Delete all MQTT data</span>|Delete all MQTT data. |
|Report|Display statistical charts and analysis reports for MQTT topics.|
|Update|Update information. |


### MQTT Report

A report dialog that analyzes and visualizes received MQTT message trends, statistical information, and topic hierarchies from various perspectives.

![](./images/en/mqtt_report.png)

| Tab | Contents |
| ---- | ---- |
| By Client ID | Aggregates and displays message counts and data volume per MQTT Client ID.|
| By Source IP | Aggregates message counts and data volume per sender IP address.|
| By Topic | Aggregates message counts and data volume ratios per MQTT topic.|
| Heatmap | Visualizes message reception frequency over time using a heatmap to identify peak usage times.|
| By Status | Displays the distribution and ratio of topics by status level (Normal, Warning, Mild, etc.).|
| Topic Hierarchy Treemap | Visualizes the hierarchical structure of MQTT topics (slash-delimited) using a Treemap to quickly grasp data volume at each level.|
| 3D Chart | Plots correlations between topics, senders, and data volume in 3D space for spatial analysis.|


### MQTT settings

MQTT-related settings in the map settings are indicated by yellow arrows.

![](./images/en/mqtt_mqtt_settings.png)


There are settings to enable/disable it and to record data received via MQTT to syslog.

### startup parameters

```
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
```


## MCP Server

It has an MCP server function for AI to use TWSNMP FK.

### MCP Server Settings

The settings related to MCP server in the map settings are in the yellow box.

![](./images/en/mcp_mcp_server_settings.png)

|Item|Content|
|----|---|
|MCP Server Transport|Select OFF/SSE/StreamableHTTP.|
|MCP Server Endpoint|Specify the IP address and port to receive.<br>Local only: `127.0.0.1:8089`<br>All addresses: `:8089` |
|MCP Token|Optional bearer token verified against the HTTP `Authorization` header (`Authorization: Bearer <token>` or `Authorization: <token>`). |
|MCP Allow IP|Comma-separated list of allowed client IP addresses. |

### MCP Server Features

The TWSNMP FK MCP (Management Control Protocol) server provides tools for network monitoring, SNMP management, and device control. 

[MCP server specifications](./mcp.html)

[MCP server prompt specifications](./mcp_prompt.html)

[MCP server system prompt](https://github.com/twsnmp/twsnmpfk/blob/main/docs/prompt.md)

## Anomaly

The screen of the anomaly detection list (Menu: "Anomaly"). Displays items for which analysis is performed in the polling log settings.

![](./images/en/ai.png)


| Items | Contents |
| ---- | ---- |
| anomaly score | A deviation value that indicates the degree of anomaly of analysis results.<br> 50 is average. Large values indicate a high degree of anomaly.|
| Node name | The name of the node to be analyzed.|
| Polling | Polling for anomaly detection.|
| Data count | The number of data points analyzed. If small, the accuracy will be lower.|
| Last time | The last date and time of analysis.|
| Report | Displays reports on the selected anomaly detection results.|
| clear| Clear the selected anomaly detection results.|
| Reload | Update the anomaly list to the latest state.|

### AI anomaly score heatmap

This is a report showing an anomaly score on a daily heat map.It indicates that the red color is the time when the anomaly has occurred.

![](./images/en/ai_ai_anomaly_score_heatmap.png)

### AI anomaly score percentage

The percentage of the anomaly score in the entire period is shown in a circular graph.

![](./images/en/ai_ai_anomaly_score_percentage.png)


### AI anomaly score time chart

This is a report that displays an anomaly score in chronological order.

![](./images/en/ai_ai_anomaly_score_time_chart.png)

## Report

This is the comprehensive sensor and agent report screen (menu "Report").
It aggregates and visualizes data collected from various sensors and agents such as syslog, twpcap, twBlueScan, twWifiScan, twwinlog, MQTT, and SNMP TRAP, across dedicated tabs for Wi-Fi APs, Bluetooth (BLE), Environmental Sensors, Packet Analysis (Pcap), Windows Security Events, and twagentneo agents.

![](./images/en/sensor_report.png)

| Tab | Contents |
| ---- | ---- |
| Sensors | List of all registered sensors, state, type, sent/received message counts, last seen timestamp, and monitoring status. |
| Wi-Fi AP | Report of Wi-Fi access points detected via twWifiScan (SSID, BSSID, RSSI, channel, encryption). |
| Bluetooth (BLE) | Proximity detection report for Bluetooth / BLE beacons and devices (smartwatches, tags, etc.) detected via twBlueScan. |
| Environmental Sensors | List and time-series reports for environmental sensors (temperature, humidity, pressure, CO2, etc.). |
| Pcap Packet Analysis | Traffic analysis and protocol breakdown from packets captured via twpcap. |
| Windows Events | Audit aggregation and trust score analysis of Windows security event logs (logon/logoff, account management, process tracking) via twwinlog. |
| twagentneo | Operational status, resource utilization, and monitored processes for twagentneo agent hosts. |

| Action Button | Action |
| ---- | ---- |
| Clear All | Clears all report data in the currently selected tab. |
| CSV | Exports the displayed report data in CSV format. |
| Excel | Exports the displayed report data in Excel (.xlsx) format. |
| Reload | Reloads report data with the latest state. |

### Wi-Fi AP Report

Displays a list of nearby Wi-Fi access points (SSID, BSSID, RSSI, channel, vendor) detected via twWifiScan, along with a channel distribution graph.

![](./images/en/report_wifi.png)

### Bluetooth (BLE) Report

Detection report for Bluetooth / BLE beacons and devices (smartwatches, tags, etc.) detected via twBlueScan, showing vendor share pie chart, signal strength (RSSI) distribution, and detected device list.

![](./images/en/report_bluetooth.png)

### Environmental Sensors Report

Aggregates and visualizes measurements from environmental sensors (temperature, humidity, atmospheric pressure, CO2), power monitors, motion/light sensors, and global environmental / disaster / space weather open APIs (`env` polling). Supports sub-tabs for "Environmental Sensors", "Power Sensors", "Motion Sensors", and "Earth & Disaster" (with KPI summary cards for earthquakes, lightning, space weather, and weather).

![](./images/en/report_env.png)

![](./images/en/report_earth_env.png)

### Pcap Packet Analysis Report

Analyzes network packet captures from twpcap, providing breakdown statistics for EtherTypes, DNS queries and responses, RADIUS authentication flows, and TLS encrypted session flows.

![](./images/en/report_pcap.png)

### Windows Events Report

Aggregates and audits Windows security event logs collected via twwinlog (Event ID, logon/logoff, account management, Kerberos authentication, privilege use, process creation, scheduled tasks).

![](./images/en/report_winlog.png)

### twagentneo Report

Monitors operational status, AI threat analysis (via tensai), file integrity monitoring (FIM), security configuration assessment (SCA), and process TCP flows from twagentneo agents.

![](./images/en/report_agent.png)

### Correlation Analysis Report

Discovers and analyzes correlations between polling log time-series across the same or different nodes using statistical methods (Pearson, Spearman, Kendall, Cross-Correlation, Distance Correlation) and tensai ML algorithms (Neural MLP, LSTM, kNN Regime). Supports all-vs-all / 1-vs-N discovery, correlation network graphs, time-series, scatter, lag profile, and variable matrix charts.

![](./images/en/report_correlation_discover.png)

![](./images/en/report_correlation_pair.png)

### Network Diagram Report (nwdiag)

Automatically generates an nwdiag-style horizontal-bus IPv4 subnet network diagram (SVG) from map nodes, networks, lines, ARP tables, and VLAN data. Includes **Diagram**, **PlantUML**, and **Subnet Settings** sub-tabs with controls for aggregation prefix, VLAN grouping, line-based bridge inference, ARP host inclusion, leaf range collapsing, short IP notation, state display, and per-subnet name/color/order customization, plus PlantUML code copy and `.puml` export.

![](./images/en/report_nwdiag.png)

## System

System information screen. It consists of two tabs: **Status** and **Resource Monitor**.

- **Status**: Displays daemon health (HEALTHY/ERROR), uptime, version, server clock, KPI cards for CPU/Memory/Disk/DB Size, and live operational status with port conflict error detection for built-in receiver servers (Syslog, SNMP Trap, NetFlow, sFlow, MQTT, OpenTelemetry gRPC/HTTP, ARP Watch, SSH, TCP, etc.).
- **Resource Monitor**: Displays chronological resource and network traffic charts along with the system metrics history table.

![](./images/en/system.png)

### Resource Monitor

![](./images/en/system_monitor.png)


| Items | Contents |
| ---- | ---- |
| Date and time | It is the date and time when System information is recorded.|
| CPU | CPU usage rate.|
| Memory | Memory usage rate.|
| Disk | Data folder is the usage rate of disks.|
| Load | load.|
| Communication amount | LAN port communication amount.|
| Connection number | TCP connection number.|
| Process | Total number of processes.|
| DB size | Database size.|
| Size prediction | Database size and disk usage rate are forecast for one year.|
| Backup | Get backup.|
| Reload | Update System information to the latest state.|

### Size prediction

This is a year forecast for the database size and disk usage rate.

![](./images/en/system_size_prediction.png)

## Map settings

This is the screen to set the management map.

![](./images/en/map_conf.png)


| Items | Contents |
| ---- | ---- |
| Map name | Map name.It will be displayed in the upper left of the screen.<br> Please give your favorite name.|
| Icon size | It is the size of the icon to be displayed on the map.|
| Polling interval | Default polling interval.|
| Timeout | Default timeout.|
| Retry | Default number of retry times.|
| Log saving days | It is the number of days to save the log.The log will be deleted automatically after passing.|
| SNMP mode | SNMP version and type of encryption.(SNMPV1, SNMPv2C, SNMPv3) |
| SNMP Community | Community name for SNMPV1, V2C.|
| SNMP user | User name at SNMPv3.|
| SNMP password | Password name for SNMPv3.|
| Syslog | Receive syslog.|
| SNMP Trap | Receive SNMP Trap.|
| SSH Seerver | SSH Server|
| ARP Watch | Enable ARP monitoring function.|


### LLM Settings (AI Provider Configuration)

Configuration for setting up the LLM provider used by TWSNMP FK's AI integration features (Node AI Diagnosis, Log Explanation, AI Polling Assistant, and Report AI Summaries).

![](./images/en/llm_setting.png)

| Items | Contents |
| ---- | ---- |
| LLM provider | Select the AI provider to use (Ollama, OpenAI, Gemini, Claude, DeepSeek, etc.).|
| LLM URL | Specify the provider API endpoint URL (Default for Ollama: `http://localhost:11434`).|
| LLM API key | Enter the authentication API key for cloud providers (leave blank for local LLM).|
| LLM model | Enter the model name to use (e.g., `gpt-oss`, `llama3`, `gpt-4o`, etc.).|

> [!TIP]
> **Recommended: Local LLM (Ollama)**
> When using cloud LLMs (such as OpenAI or Gemini), network topology, hostnames, IP addresses, and Syslog log contents may be sent to external cloud servers.
> Using a **Local LLM like Ollama (`ollama run gpt-oss`)** allows you to process all AI analysis completely on-premises with **zero external data transmission, full privacy compliance, and zero API usage cost**. Local LLM deployment is strongly recommended for secure network monitoring environments.

### Local LLM Models & GPU Management (tensai)

Integrates a fully local LLM engine (tensai) that runs directly inside the application without requiring an external Ollama server. Supports GPU hardware acceleration via WebGPU and one-click downloading/managing of GGUF models.

![](./images/en/llm_local_model.png)


### When you want to change the receiving port of syslog, SNMP Trap

The port number is specified by the startup parameter of the program.


```
  -syslogPort int
    	Syslog port (default 514)
  -trapPort int
      SNMP TRAP port (default 162)
  -sshdPort int
      SSH Server port (default 2022)
```

> If SYSLOG or SNMP Trap cannot be received, check the OS and security software firewall settings.

## Notification settings

This is the screen to set the notification.

![](./images/en/notify_conf.png)

| Items | Contents |
| ---- | ---- |
|Provider|Select from smtp/Google/Microsoft/Microsoft (Custom Server).|
|Client ID|The OAuth2 (Google/Microsoft) client ID.|
|Client Secret|The OAuth2 (Google/Microsoft) client secret.|
|Tenant Name|The OAuth2 (Microsoft) tenant name.|
| Mail server | Specify a mail server to send notification emails.<br> Host name or IP address: port number |
| Do not check the server certificate | Check when the specified mail server is self certificate.|
| User | Set a user ID for authentication.|
| Password | Set the password for authentication|
| Form | Sending source email address.|
| To | Notification email destination email address.<BR> You can specify multiple by separation of comma.|
|Subject | Notification email subject.|
| Notification level | Specify the monitoring level to send disability notifications.|
| Notification interval | Specify the interval to check the notification.|
| Regular report | Send a daily report.|
| Repair notification | We will also send an email when you repair.|
|Notification Webhook|Specify the URL of the webhook to be POSTed in the event of a failure.|
|Report Webhook|Specify the URL of the webhook to be POSTed during periodic reports.|
| Command execution | Run the command specified in the state parameter when the map changes.<br> $ Level is in the map.0: Severe, 1: Mild, 2: Note, 3: Normal, -1: Unknown |
| Sounds played during severe disorders | Specify the audio file to play when the state of the map is severe.|
| Sounds played during mild disability | Specify the audio file to be played when the state of the map is mild.|


### Email send test

Click the <Test> button to send the test email with the configured content.


## AI analysis setting

This is the screen to set AI analysis.

![](./images/en/ai_conf.png)


| Items | Contents |
| ---- | ---- |
| Level to be high | Specify the deviation level of AI analysis determined as severe disorder.|
| Level to be low | Specify the deviation level of AI analysis determined as mild disorder.|
| Level to be warn | Specify the deviation level of AI analysis determined as a disorder.|


### About AI analysis

- The AI analysis is implemented by setting the log mode to "AI analysis" in the polling settings.
- An anomaly detection of the numerical data of the polling result in isolation forest.
- The results are set to deviation values.
- The deviation value is familiar to school results.It shows how rare it is.
- So, the disability level setting is an expression of once every 10,000 times.


## Location map settings

This is the screen to set the map.

![](./images/en/loc_conf.png)

| Items | Contents |
| ---- | ---- |
| Style | Specify the map style.Specify in URL or JSON.|
| Central coordinates | The central coordinates on the map are in the order of longitude and latitude.<br>Example: 135.3338576281734, 39.614306840830096 |
| Zoom | Specify the enlargement level of the map.|
| Icon size | Specify the size of the icon to be displayed.|

### About map style

The map is displayed using Maplibre GL JS.The map to be displayed is specified in the style.
You can specify it with URL or JSON.Search for MAPLIBRE GL JS and find something suitable.


##### URL example

```
https://tile.openstreetmap.jp/styles/osm-bright-ja/style.json
```


##### JSON example

```json
{
			 	"version": 8,
			 	"sources": {
			 		"MIERUNEMAP": {
						"type": "raster",
			 			"tiles": ["https://tile.mierune.co.jp/mierune_mono/{z}/{x}/{y}.png"],
						"tileSize": 256,
			 			"attribution":
			 				"Maptiles by <a href='https://mierune.co.jp/' target='_blank'>MIERUNE</a>, under CC BY. Data by <a href='https://osm.org/copyright' target='_blank'>OpenStreetMap</a> contributors, under ODbL."
			 		}
			 	},
			 	"layers": [
					{
						"id": "MIERUNEMAP",
		 				"type": "raster",
			 			"source": "MIERUNEMAP",
			 			"minzoom": 0,
			 			"maxzoom": 18
			 		}
			 	]
}
```


## Icon management

This is a screen that manages the icon.

![](./images/en/icon_conf.png)

| Items | Contents |
| ---- | ---- |
| Icon | It is an image of an icon.|
| Name | Name when choosing.You can attach it freely.|
| Code | icon code.|
| Added | Add a new icon.|
| Edit | Edit the name of the selected icon.|
| Delete| Delete the selected icon.|
| Help | Display this help.|
| Close | Close the setting screen.|

### Icon editing screen

![](./images/en/icon_conf_icon_editing_screen.png)

| Items | Contents |
| ---- | ---- |
| Icon | Select an icon.The name of the web font of the MDI icon.|
| Name | Give the icon your favorite name.|

## Device Panel Management

In **Settings → Device Panel**, you can browse the 38 built-in device models and create, edit, or delete custom device models.

![](./images/en/device_panel_conf.png)

### Port Coordinate Calibration

When creating or editing a custom device model, upload your own device image (PNG / JPEG / WebP / SVG) and place port pins by dragging or using **2-Point Grid Align** (with configurable row count). You can also define SNMP auto-detection rules (`sysDescr` / `ENTITY-MIB` regex and physical port count bounds) and import/export model definitions as JSON.

![](./images/en/device_calibration.png)

## MIB management

This is a screen that manages SNMP MIB.

![](./images/en/mib_conf.png)

| Items | Contents |
| ---- | ---- |
| Type | It is a type of built -in or reading.|
| Name | MIB module name.|
| File | It is a read file name.|
| Error | An error when you read it.|
| MIB Tree | Displays MIB tree.|
| Help | Display this help.|
| Close | Close the setting screen.|

### MIB tree screen

![](./images/en/mib_conf_mib_tree_screen.png)


## File in the datastore

You can customize it by saving the following files in the data folder.

| File | Contents |
| --- | --- |
| twsnmpfk.db | Database file.If it does not exist, it will be created automatically.|
| services.txt | This is a file to use the service name conversion.(Optional) |
| mac-vendors-export.csv | Mac A database that indicates the relationship between the MAC address and the vendor name.(Optional) |
| polling.json | Polling settings (optional) |
| mail_test.html | Notification test mail template (optional) |
| mail_notify.html | Notification mail template (optional) |
| Mail_repot.html | Template of report mail (optional) |
| geoip.mmdb | Geo IP database (optional) |
| extmibs/*| Additional reading extended MIB (optional) |
| icons/*| icon images file png or jpeg (optional) |

## Usage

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
|sshdPort <port>| SSH Server Receive Port (Default 2022)|
|netflowPort <port>| NetFlow/IPFIX receive port (default 2055)|
|sFlowPort <port>| sFlow receiving port (default 6343)|
|tcpdPort <port>| TCP log receiving port (default 8086)|
|otelCert <file>|OpenTelemetry server certificate|
|otelKey <file>|OpenTelemetry server private key|
|otelGRPCPPort <number>|GRPC port number for OpenTelemetry |
|otelHTTPPort <file>|OpenTelemetry HTTP port number|
| mqttTCPPort |MQTT server TCP port (default 1883)|
| mqttWSPort |MQTT server Websock port (default 1884)|
| mqttCert |MQTT server cert path|
| mqttKey |MQTT server key path|
| mqttFrom |MQTT server Client|
| mqttUsers |MQTT server User ID and password list|
| mcpCert |MCP server cert path|
| mcpKey |MCP server key path|
| notifyOAuth2Port |OAuth2 redirect port (default 8180)|

## Configuration File

Place .twsnmpfk.ini in a folder in the datastore and loads the boot parameters from the configuration file.The format is

```ini:.twsnmpfk.ini
#lang=ja
#maxDispLog=10000
#lock=map

[logger]
syslogPort=8514
trapPort=8162
netflowPort=2056
sshdPort=2023
#tcpdPort=8086
#sFlowPort=6343

[OTel]
#otelGRPCPort=4317
#otelHTTPPort=4318
#otelCert=
#otelKey=
#otelCA=

[client]
#clientCert=
#clientKey=
#caCert=

[MCP]
#mcpCert=
#mcpKey=

[MQTT]
#mqttTCPPort=1883
#mqttWSPort=1884

```