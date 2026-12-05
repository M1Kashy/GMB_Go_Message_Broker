# Message broker on Go (GMB)

Http broker based on GO

## About

- **__Architecture__** - __MVC__

- **Broker** - Folder with broker

- **Test** - Test http1 & http2

## Start guide

### 1. Clone repository
```bash
git clone github.com/M1Kashy/GMB_Go_Message_Broker
```
### 2. Certificates and Keys

**Before starting the broker, you need to obtain or generate a certificate and a key.** If you don't have them, follow these steps to generate local ones:

1. **Install `mkcert`:**

   ```bash
   sudo apt install mkcert libnss3-tools
   ```

2. **Install the local Certificate Authority (CA):**

   ```bash
   mkcert -install
   ```

3. **Navigate to the target directory:**

   ```bash
   cd broker/Servers/http1And2
   ```

4. **Generate the certificate and key files:**

   ```bash
   mkcert -cert-file cert.pem -key-file key.pem localhost 127.0.0.1 ::1
   ```

---

### 3. Start the Broker

You can configure the broker startup using the following command-line flags:

* **`-port`** — Server port.
* **`-queue_count`** — Number of queues.
* **`-logging`** — Enable or disable logging (`true`/`false`).
* **`-test`** — Run in test mode *(see the `test` directory for details)*.
* **`-certFile`** — Path to the certificate file *(leave blank if using the generated `cert.pem`)*.
* **`-keyFile`** — Path to the private key file *(leave blank if using the generated `key.pem`)*.