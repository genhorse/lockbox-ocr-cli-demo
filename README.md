# LockBox OCR CLI Demo (Pure Go + `llama.cpp`)

Minimal standalone command-line proof of concept demonstrating offline vision OCR on local CPU hardware—without Excel export, routing engines, databases, or external cloud APIs.

It encodes a single document image (`PNG`, `JPG`, `WEBP`), sends it to a local `llama.cpp` (`llama-server`) instance running a compact vision-language model (`Qwen3-VL-2B`), and prints the extracted text straight to `stdout`.

---

## 1. Where to Get the Runtime and Models

### Inference Runtime (`llama.cpp` / `llama-server`)
* Official repository and prebuilt release binaries: `https://github.com/ggml-org/llama.cpp/releases`
* Download the archive matching your OS and CPU/GPU setup (for example, Windows CPU/Vulkan or Linux/macOS builds) and extract `llama-server` (or `llama-server.exe`).

### Vision-Language Model (`Qwen3-VL-2B-Instruct` GGUF + Multimodal Projector)
* Search Hugging Face (`https://huggingface.co`) for `Qwen3-VL-2B-Instruct-GGUF` (or `Qwen3VL-2B-Instruct` GGUF quantizations).
* Download both files into a local directory (for example, `./models/`):
  1. Main GGUF model weights: `Qwen3VL-2B-Instruct-Q4_K_M.gguf`
  2. Multimodal vision projector (`mmproj`): `mmproj-Qwen3VL-2B-Instruct-F16.gguf`

---

## 2. Start Local `llama-server`

Start `llama-server` locally on port `8082` (CPU-only example using 8 threads):

~~~bash
./llama-server \
  -m ./models/Qwen3VL-2B-Instruct-Q4_K_M.gguf \
  --mmproj ./models/mmproj-Qwen3VL-2B-Instruct-F16.gguf \
  --host 127.0.0.1 \
  --port 8082 \
  -t 8 \
  -c 4096
~~~

On Windows (PowerShell or CMD), replace ./llama-server with llama-server.exe and adjust paths accordingly.

## 3. Build and Run the Pure Go CLI

### Build a zero-dependency static binary (CGO_ENABLED=0):

~~~bash
CGO_ENABLED=0 go build -o lockbox-ocr-cli-demo .
~~~

### Run OCR on a scanned delivery note or invoice and print the extracted text to the console:

~~~bash
./lockbox-ocr-cli-demo -image ./delivery_note.png
~~~

### Available CLI flags:

* `-image` — Path to input image (.png, .jpg, .jpeg, .webp)
* `-endpoint` — Local llama-server URL (default: `http://127.0.0.1:8082/v1/chat/completions`)
* `-model` — Model name passed in request payload (default: `Qwen3VL-2B-Instruct-Q4_K_M.gguf`)
* `-prompt` — Custom extraction instruction in English
* `-max-tokens` — Maximum generated tokens (default: 1024)
* `-timeout` — HTTP timeout in seconds (default: 180)

## 4. Sample Input and Console Output

Sample test document (`samples/Delivery_Note_ORD-2026-1121.png`):

![Sample Delivery Note](samples/Delivery_Note_ORD-2026-1121.png)

Run the CLI binary against the sample image:

~~~bash
./lockbox-ocr-cli-demo -image ./samples/Delivery_Note_ORD-2026-1121.png
~~~

### Example console output:

## 4. Sample Input and Console Output

Sample document (`samples/Delivery_Note_ORD-2026-1121.png`):

![Sample Delivery Note](samples/Delivery_Note_ORD-2026-1121.png)

Actual CLI run on Windows (CPU-only `llama-server` with `Qwen3-VL-2B-Instruct-Q4_K_M.gguf`):

~~~text
$ ./lockbox-ocr-cli-demo.exe -image ./samples/Delivery_Note_ORD-2026-1121.png
COMMERCIAL DELIVERY NOTE
Doc #: ORD-2026-1121

SUPPLIER / ISSUER:
Bavaria Electro GmbH
Industriestrasse 44, Munich, DE

SHIP TO / CLIENT:
Kiel Marine Systems
Port Terminal Gate 4, Kiel, DE

Order ID: ORD-2026-1121
Order Date: 2026-09-28
Delivery Status: Delivered
Sales Rep ID: REP-02
Payment Terms: Net 30 Days
Currency: USD ($)

SKU           Product Description           Qty     Unit Price     Line Total
IND-102      DIN-Rail Power Supply 240W     20      83.40      1668.00

TOTAL INVOICE AMOUNT: $1,668.00

GOODS RECEIVED & VERIFIED
Status: Delivered | 2026-09-28

[Completed in 15.33s]
~~~

---

## Full Commercial Core & IP Acquisition ($25,000)

This repository contains only a minimal open-source CLI demonstration of the vision-OCR step (MIT License).

The complete production suite—**LockBox Analytics v2.5.1** and **LockBoxPlugins v1.0.7** — is a proprietary cross-platform system (Windows, Linux, macOS) built in Pure Go (`CGO_ENABLED=0`), C++, and Cython, designed to run 100% offline on a standard 16 GB RAM office laptop with zero GPU:

* **End-to-End Logistics & Accounting Automation:** Turns a morning batch of scanned delivery notes into optimized delivery routes, printable vehicle loading maps, and structured `.xlsx` sheets for accounting, tax reporting, and bank-client imports.
* **Two-Stage Local AI Pipeline:** Combines on-demand `Qwen3-VL-2B` vision extraction (automatically unloading VLM weights after processing to save RAM) with `Gemma-4-E2B` deterministic normalization and hash-based duplicate skipping.
* **Modular Plugin Suite & Extensibility:** Includes `scannerd`, `logisticsd`, `dbanalyticsd`, dynamic schema inspection, and external JS hooks for client-specific ERP/bank spreadsheet formats without recompiling the core.
* **Offline Commercial Licensing:** Built-in hardware-bound `RSA-PSS` license verification for clean B2B distribution.

Full intellectual property rights and complete source code ownership are available for acquisition for **$25,000** by an SMB systems integrator or B2B software vendor, including direct architectural onboarding for your engineering team and technical specification templates for delegating custom client plugins.

* **Author:** Gennadiy Konev — Principal Systems Architect (Former Senior Application Developer at Oracle), Kharkiv, Ukraine
* **LinkedIn:** https://www.linkedin.com/in/gennadiy-konev/
