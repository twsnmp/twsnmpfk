# Auto Discovery

Screen for automatically discovering network devices and hosts not yet registered on the map.

## Settings Parameters

* **Discovery Mode**
  Choose between **IP Range Scan** (scans Start IP to End IP) and **Seed Recursive Discovery** (recursively traverses neighbors from seed IPs via LLDP/CDP/ARP/routing tables).
* **Start IP / End IP**
  (IP Range Scan) Start and end addresses of the IP address range to search.
* **Seed IPs / Max Hops / Max Discovered Nodes / Allowed CIDRs**
  (Seed Recursive Discovery) Comma-separated seed IP addresses, maximum hop depth, node limit, and allowed CIDR ranges (defaults to RFC1918 private space when empty).
* **mDNS/SSDP/Traceroute Supplement**
  Uses local service discovery (mDNS/SSDP) and Traceroute to supplement discovered nodes and paths.
* **Timeout**
  PING timeout in seconds for verifying host availability.
* **Retry**
  Number of PING retries.
* **Port scan**
  Performs a port scan on discovered nodes to identify running services (caution: may trigger security software alerts).
* **Polling automatic setting**
  Automatically creates and assigns polling monitors to discovered nodes.
* **Recheck**
  Rechecks already registered nodes.
* **Add Network**
  Automatically generates network elements on the map based on discovered subnets.
* **Auto Line Connection**
  Uses the topology discovery engine (LLDP, CDP, STP, FDB, ARP tables) to automatically create physical/logical lines between nodes ("None", "Strict (Certain only)", "Speculative (Infer connections)").
* **Auto Layout**
  Automatically organizes map node layout when discovery completes ("None", "Hierarchical (Tree)", "Cluster (Hub & Spoke)", "Categorized (Device Type)", "VLAN/Subnet Cluster").
* **Additional SNMP Settings**
  List of SNMP credentials to try during discovery. If there is no response using the base map SNMP settings, the credentials in this list will be tried in order. If no additional settings are specified, only the map SNMP settings are used.

## Button Descriptions

* **[Start]** : Starts the discovery process and opens the status view.
* **[Auto IP Range]** : Automatically sets the IP address range (Class C) based on the local machine's IP address.
* **[Help]** : Displays this help.
* **[Close]** : Closes the window.
* **[Stop]** : (On status view) Stops the active discovery process.

## Status Descriptions

* **Status view during execution**
  Displays current execution phase (local service probing, scanning, waiting, auto-connecting, auto-layout), elapsed time, sent/waiting counts (or queued/visited/candidates and hop count in seed mode), discovered nodes, and SNMP-responsive nodes in real-time.
* **Additional status with port scanning**
  If port scanning is enabled, displays the count of nodes running services such as Web, Mail, SSH, File, RDP/VNC, and LDAP/AD.
