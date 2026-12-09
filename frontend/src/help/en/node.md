# Node

List of managed nodes, settings parameters, and detailed performance reports. KPI summary cards at the top display Total Nodes, Normal, Alert (High/Low), and Warn / Other counts.

## Table Columns

* **State**
  Status of the node (Severe, Mild, Warn, Recovery, Normal, Unknown).
* **Name**
  Registered name of the node.
* **IP Address**
  IP address or hostname of the node.
* **MAC Address**
  MAC address of the node.
* **Vendor**
  Vendor name resolved from the MAC address OUI.
* **Description**
  Supplementary description or memo.

## Button Descriptions

* **[Edit]** : Open the node configuration editor (to edit IP, icon, SNMP/SSH authentication, etc.).
* **[Polling]** : View the list of pollings (monitoring tasks) defined for the selected node.
* **[AI Diagnose]** : Comprehensive diagnosis of node status, related logs, and responses using AI (LLM). Results can be copied or exported.
* **[Report]** : Open the node's detailed diagnostic and performance reports.
* **[Action]** : Dropdown button for executing network tools (PING, MIB Browser, gNMI Tool, Wake on LAN, AI Diagnose).
* **[Delete]** : Delete the selected nodes from the map and monitoring database.
* **[Recheck]** : Run all pollings for the selected nodes immediately.
* **[SSH Config/Exec]** : Open the SSH Config Backup & Batch Execution modal for the selected nodes to fetch/compare device configurations or execute preset/custom commands via SSH.
* **[Map Items]** : Switch view to map items list (lines, networks, drawing items).
* **[Check All]** : Run all pollings for all nodes immediately.
* **[CSV]** : Export the node list to a CSV file.
* **[Excel]** : Export the node list to an Excel file.
* **[Reload]** : Refresh the node list.

## Node Polling List

Polling settings list screen for the selected node.

* **[Add]** : Add a new polling to the node.
* **[Edit]** : Edit the selected polling.
* **[Copy]** : Duplicate the selected polling.
* **[Report]** : Display the performance history reports for the selected polling.
* **[Delete]** : Delete the selected polling.
* **[Reload]** : Refresh the polling list.
* **[Close]** : Close the polling list screen.

## Node Report Tabs

* **Basic Info**
  Displays basic node profiles, overall statuses, and quick action buttons.
* **Downtime & SLA**
  Displays overall node SLA (availability %), incident counts (with ongoing status), MTTR (mean time to recovery), max/total downtime summary cards, downtime & SLA ranking chart per polling item, and a detailed polling breakdown table.
* **Memo**
  Free-text area for writing local notes and attaching device appearance images (photos) for physical identification.
* **Log**
  Event logs related to the selected node.
* **Panel**
  Visual representation of the node's port layout (VPanel). Ports can be filtered to physical only, and the panel orientation can be rotated.
* **Host Info**
  Information retrieved from SNMP Host Resources MIB (CPU usage, system uptime, host name, etc.). Only available if the node supports Host Resources MIB.
* **Storage**
  Storage capacity details (RAM, Disk partitions). Select a row to create a storage space monitoring polling. Only available if the node supports Host Resources MIB.
* **Device**
  Details of recognized hardware components (CPUs, drives, ports, etc.). Only available if the node supports Host Resources MIB.
* **File System**
  Details of mounted file systems. Only available if the node supports Host Resources MIB.
* **Process**
  List of running processes. Select a row to create a process monitoring polling. Only available if the node supports Host Resources MIB.

* **[AI Explain]**
  Sends current tab data (excluding basic info and memo tabs) to AI (LLM) for health diagnostics, resource analysis, and remediation advice (only visible when AI integration is enabled).
