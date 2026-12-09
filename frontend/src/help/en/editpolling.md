# Polling Editing

Screen for creating a new polling monitor or editing the settings of an existing one.

## Settings Parameters

* **Node**
  Target node associated with the polling monitor (mandatory when creating a new monitor, changeable when editing).
* **Name**
  Name of the polling monitor.
* **Level**
  Severity level when a failure is detected (e.g., Severe, Mild, Warn).
* **Type**
  Monitoring method (PING, SNMP, TCP, HTTP, gRPC, TLS, DNS, SSH/SFTP, OpenTelemetry, Env / Earth & Disaster, Command, etc.).
* **Mode**
  Operation mode based on the selected type. Selecting a type automatically displays a dynamic dropdown of available modes (supports PING, SNMP, HTTP, TCP, TLS, DNS, SSH, gRPC, Syslog, NTP, STUN, OpenTelemetry, Env, etc.).
  * **PING Smokeping Mode (`smoke`)**: Measures statistical metrics (min, max, mean/avg, median response time, packet loss rate %, jitter) by sending continuous PING packets in short intervals.
  * **Log Sigma Mode (`sigma`)**: Evaluates incoming log streams against Sigma rule detection engines in real-time.
  * **HTTP LLM Mode (`llm/openai`, `llm/ollama`)**: Monitors OpenAI/vLLM (`/v1/models`) or Ollama (`/api/tags`) endpoints with API authentication for available model count and latency (`rtt_ms`).
  * **OpenTelemetry Mode (`metric`, `trace`, `heartbeat`)**: Evaluates received OTel metric values, trace error rate / duration (avg / P95), or telemetry reception timeout (heartbeat).
  * **TLS PQC Readiness Mode (`pqc`)**: Verifies Post-Quantum Cryptography (PQC) key exchange and ML-DSA certificate support on TLS endpoints (specify `kex`, `full`, or algorithms such as `X25519MLKEM768` in Script).
  * **Env / Earth & Disaster Mode (`weather`, `quake`, `liden`, `space`)**: Polls global open APIs for weather/pressure/CAPE (Open-Meteo), earthquakes (P2PQuake/JMA/USGS), lightning strikes (JMA LIDEN/Open-Meteo), and space weather/solar flares/Kp-index (NOAA SWPC), with shared caching and automatic node coordinate resolution.
* **Log mode**
  Method to save and process the results log ("None", "Always", "On change", "Anomaly").
* **MQTT server URL**
  Broker URL for sending polling results via MQTT (e.g., `tcp://localhost:1883`).
* **Topic**
  MQTT topic to publish to (default: `twsnmpfk/polling`).
* **Sent data columns**
  Comma-separated list of variable names to publish via MQTT.
* **Anomaly mode**
  (Visible only when Log mode is "Anomaly") Anomaly detection algorithm type ("Isolation Forest", "Hotelling's Theory", "k-NN", "Mahalanobis Distance", "Basic Statistics (Z-Score)", "Local Outlier Factor (LOF)", "Autoencoder", "LSTM (Recurrent Neural Network)").
* **Variables to vectorize**
  (Visible only when Log mode is "Anomaly") Comma-separated variable names of numerical data to analyze.
* **Parameter**
  Configuration parameters depending on type and mode. Dynamic placeholder examples, configuration guidance, and list of usable script variables are automatically displayed below the input field according to the selected type and mode.
  * **PING Smokeping Mode Example**: `count=10,size=64,ttl=64` (`count`: continuous ping count, `size`: packet size, `ttl`: TTL)
  * **Example: Mail Monitoring (IMAP/POP3)**
    * **Mail Server**: Hostname or IP address of the IMAP/POP3 server.
    * **Port**: Port number (commonly 993 for IMAP, 995 for POP3).
    * **User Name**: User account name for the mailbox.
    * **Password**: Password.
    * **Protocol**: IMAP or POP3.
    * **Secure Connection**: Enables SSL/TLS.
    * **Keyword**: Search keyword filter for subjects or bodies (optional).
  * **Example: STUN Monitoring**
    * **Parameter**: STUN server (e.g. `stun.cloudflare.com:3478`, default: `stun.cloudflare.com:3478`)
    * **Mode**: `ipv4` (default) or `ipv6`
* **Filter**
  Regex or search filter condition depending on type and mode.
* **Extract pattern**
  Grok pattern to extract structured variable values from raw text/logs.
* **Script**
  JavaScript code to determine failure conditions or calculate custom variables (Evaluates to `true` for normal state, `false` for failure).
  * **Variables available in PING Smokeping Mode**:
    * `rtt` / `avg` / `mean`: Mean response time in nanoseconds
    * `min`: Minimum response time in nanoseconds
    * `max`: Maximum response time in nanoseconds
    * `median`: Median response time in nanoseconds
    * `jitter`: Jitter (`max - min`) in nanoseconds
    * `loss`: Packet loss rate (`0.0` to `100.0` %)
    * `fail` / `lossCount`: Number of lost packets
    * `count`: Total count of pings sent
    * `ttl`: RecvTTL
    * Example: `loss < 10.0 && avg < 100 * 1000 * 1000` (Normal if packet loss < 10% and avg response time < 100ms)
  * **Variables available in STUN Monitoring**:
    * `ip`: Mapped global IP address
    * `oldip`: Previously observed global IP address
    * `port`: Mapped port number
    * `host`: Reverse DNS hostname
    * `local`: Local source IP address
    * `rtt`: Response time in nanoseconds
    * Example (Default behavior without script triggers failure state when IP changes): `oldip == '' || oldip == ip` (IP change detection), `rtt < 500 * 1000 * 1000` (RTT under 500ms)
* **Polling interval**
  Time interval in seconds between execution checks.
* **Timeout**
  Response timeout limit in seconds.
* **Retry**
  Number of retry attempts if a timeout occurs.
* **Fail Tolerance (sec)**
  Duration in seconds that a failure condition must persist before transitioning to a failed state (0–86400s).
* **Repair Tolerance (sec)**
  Duration in seconds that a normal condition must persist before transitioning back to a recovered state (0–86400s).
* **Failure Action**
  Actions to execute upon failure detection (WOL, Mail, Webhook, command execution, etc.).
* **Return action**
  Actions to execute when the state recovers from a failure.

## Button Descriptions

* **[Save]** : Saves the polling configuration.
* **[AI Assist]** : AI (LLM) assistant that generates and suggests monitoring types, parameters, and JavaScript scripts based on prompt requests (Displayed only when AI integration is enabled).
* **[Help]** : Displays this help.
* **[Cancel]** : Closes the window without saving.
