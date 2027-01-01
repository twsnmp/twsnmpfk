# Node Editing

Screen for creating a new node or editing the settings of an existing node.

## Settings Parameters

* **Name**
  Display name of the node.
* **IP address**
  IP address or host name of the node.
* **Address mode**
  Resolution and tracking mode for the IP address ("Fixed IP Address", "Fixed MAC Address", "Fixed Host Name").
* **Icon**
  Icon to display on the map (standard icons or custom registered image icons).
* **Automatic confirmation when returning**
  Enables automatic acknowledgment (status reset to normal) when the node recovers from a failure state.
* **SNMP Settings (Enabled / Disabled)**
  Toggle SNMP access per node. When enabled, configure SNMP mode (v1/v2c/v3), Community, User, Password, and SNMP port.
* **SSH Settings (Enabled / Disabled)**
  Toggle SSH polling and configuration collection independently from SNMP. Configure SSH User, SSH Password, and Public key (auto-saved on first connection if blank).
* **gNMI Settings (Enabled / Disabled)**
  Toggle gNMI tool and topology collection independently. Configure gNMI User, gNMI Password, gNMI Port, and gNMI Encoding.
* **URL**
  Management URL(s) of the node (comma-separated list. Used in right-click menus and for TWSNMP federation links).
* **Description**
  Supplementary comments or notes.

## Button Descriptions

* **[Save]** : Saves node configuration changes.
* **[Help]** : Displays this help.
* **[Cancel]** : Closes the window without saving.
