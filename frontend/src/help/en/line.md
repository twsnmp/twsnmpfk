# Line Editing

Configuration screen for lines connecting nodes on the map. Opened by holding the Shift key and selecting two nodes on the map, double-clicking an existing line, or right-clicking a line and selecting **[Edit Line]**.

## Settings Parameters

* **Node 1**
  The first node connected by the line.
* **Polling 1**
  Polling monitor that determines the color (status) on Node 1's side of the line.
* **Node 2**
  The second node connected by the line.
* **Polling 2**
  Polling monitor that determines the color (status) on Node 2's side of the line.
* **Polling for information**
  Polling monitor to display dynamic values (traffic rate, PING RTT/loss, counts, etc.) on the line. Options are prefixed with `[Node Name]`.
* **Information**
  Static memo label displayed on the line (when "Polling for information" is also configured, both are shown as `measurement (info)`).
* **Thickness of the line**
  Draw thickness of the line (value from 1 to 5).
* **Port**
  Port number used when displaying the device panel view.

## Button Descriptions

* **[Connect]** : Creates a new line connection.
* **[Update]** : Saves changes to the existing line.
* **[Disconnect]** : Deletes the line connection.
* **[Help]** : Displays this help.
* **[Cancel]** : Closes the window without saving.
