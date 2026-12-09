# Server Certificate Monitor List

List for monitoring server certificate expiration and verification status.

## Table Columns

* **>**
  Detail expander. Click to expand and view details such as serial number, verification error, TLS version, key exchange, signature algorithm, and PQC readiness.
* **Status**
  Status of the certificate (e.g., severe alert for expired, warning for near expiration or self-signed).
* **Target**
  Host name or IP address to verify.
* **Port**
  Target port number.
* **Subject**
  Certificate owner information.
* **Issuer**
  Certificate issuer information.
* **PQC**
  Post-Quantum Cryptography (PQC) readiness badge (`full`: both KEX and certificate, `kex`: PQC key exchange, `cert`: PQC certificate, `none`: not supported).
* **Start**
  Start date and time of validity.
* **End**
  End date and time of validity (expiration).
* **Last confirmation**
  Date and time of the last verification.

## Button Descriptions

* **[Add]** : Displays the screen to add a monitoring target.
* **[Edit]** : Displays the screen to edit the selected monitoring target.
* **[Delete]** : Deletes the selected monitoring target.
* **[AI Explain]** : Sends all server certificate data (including normal, expiring soon, and error status) to AI (LLM) to analyze operational status, risks, and recommended actions for certificate renewal or configuration fixes (displayed only when AI integration is enabled).
* **[Reload]** : Reloads the monitor list.


## Settings Parameters

* **Target**
  Host name or IP address to verify.
* **Port**
  Target port number.
* **[Save]** : Saves the settings.
* **[Cancel]** : Closes the settings window without saving.
