<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26.11-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go Version" />
  <img src="https://img.shields.io/badge/Framework-Wails_v2-DF0000?style=for-the-badge&logo=wails&logoColor=white" alt="Wails v2" />
  <img src="https://img.shields.io/badge/Frontend-Vite_%2B_JS-646CFF?style=for-the-badge&logo=vite&logoColor=white" alt="Vite + Vanilla JS" />
  <img src="https://img.shields.io/badge/Database-SQLite3-003B57?style=for-the-badge&logo=sqlite&logoColor=white" alt="SQLite3" />
  <img src="https://img.shields.io/badge/Reports-Excelize_v2-217346?style=for-the-badge&logo=microsoftexcel&logoColor=white" alt="Excelize" />
  <img src="https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux-0078D6?style=for-the-badge&logo=windows&logoColor=white" alt="Platform" />
  <img src="https://img.shields.io/badge/License-MIT-2ea043?style=for-the-badge" alt="License" />
</p>

<p align="center">
  <a href="README.md"><kbd>&nbsp; 🇬🇧 English &nbsp;</kbd></a>
  &nbsp;&nbsp;
  <a href="docs/README_FA.md"><kbd>&nbsp; 🇮🇷 پارسی &nbsp;</kbd></a>
  &nbsp;&nbsp;
  <a href="docs/README_RU.md"><kbd>&nbsp; 🇷🇺 Русский &nbsp;</kbd></a>
</p>

<h1 align="center">🌐 Windscribe Ultra Analyzer Pro</h1>

<p align="center">
  <b>Enterprise-Grade Automated Testing, Anti-Censorship Diagnostics & Quality Auditing Suite for Windscribe VPN</b>
</p>

<p align="center">
  Windscribe Ultra Analyzer Pro is a high-performance desktop application designed to systematically benchmark, diagnose, and audit Windscribe VPN server nodes across restrictive networks and Deep Packet Inspection (DPI) environments, with dedicated optimization for **Iran** (National Information Network filtering) and **Russia** (TSPU / RKN blockades). Built with <b>Go</b> and <b>Wails v2</b>, it orchestrates the native Windscribe CLI to evaluate protocol resilience, capture live telemetry (Ping, Jitter, Download, Upload), and automatically generate professional, color-coded Excel audit sheets.
</p>

---

## 🏗️ Architecture

```mermaid
flowchart TD
    subgraph Frontend["Desktop GUI (Vite + Vanilla JS)"]
        UI["Live Telemetry Dashboard<br/>(Ping • Jitter • Download • Upload)"]
        LocTree["Hierarchical Server Tree<br/>(Continent / Country / City)"]
        ProtoMatrix["Master Protocol & Port Selector"]
        AntiCensorship["Anti-Censorship & Amnezia Controls"]
    end

    subgraph Backend["Go Core Engine (Wails v2 IPC)"]
        Orchestrator["Test Orchestrator<br/>(Queue & Stateful Resume)"]
        CLIWorker["Windscribe CLI Worker<br/>(Process Driver & Auto Disconnect)"]
        Telemetry["Telemetry & Speed Engine<br/>(speedtest-go)"]
        ExcelReporter["Automated Excelize Reporter<br/>(Color-Coded Health Matrix)"]
    end

    subgraph Storage["Storage & Artifacts"]
        DB[("SQLite Database<br/>windscribe_results.db")]
        ExcelFile["Excel Audit Workbooks<br/>Cache/Reports/session-*/*.xlsx"]
    end

    Frontend <-->|"Bidirectional Events"| Backend
    Orchestrator --> CLIWorker
    Orchestrator --> Telemetry
    Orchestrator --> DB
    Orchestrator --> ExcelReporter
    ExcelReporter --> ExcelFile
```

---

## ✨ Features

- **Multi-Location Tree Hierarchy & Online Sync**:
  - Interactive global tree organizing hundreds of server nodes by **Continent → Country / Region → Server Location**.
  - Real-time fuzzy searching across continents, countries, cities, and server aliases with auto-expansion.
  - Cascading multi-select controls with parent indeterminate state support.
  - Live online sync directly from official Windscribe APIs with automatic fallback to local snapshots.
  - Selection Modes: `Manual Select`, `Smart (Data-Driven)`, and `Discovery` (5 random servers).

- **Exhaustive Multi-Protocol & Port Scanning**:
  - Full matrix scanning covering:
    - **WireGuard**: `443`, `80`, `53`, `123`, `1194`, `65142`
    - **OpenVPN UDP**: `443`, `80`, `53`, `123`, `1194`, `54783`
    - **OpenVPN TCP**: `443`, `587`, `21`, `22`, `80`, `123`, `143`, `3306`, `8080`, `54783`, `1194`
    - **Stealth (Stunnel)**: `443`, `587`, `21`, `22`, `80`, `123`, `143`, `3306`, `8080`, `54783`, `8443`
    - **WStunnel (WebSocket)**: `443`
    - **IKEv2**: `500`
  - Unified master selector with live count badge (`X Protos, Y Ports`).

- **Anti-Censorship & Amnezia Engine Injection**:
  - On macOS, Analyzer reads the official client’s v13 engine preferences on startup. Applying changes can briefly restart Windscribe.
  - **Live Engine Parameter Injection**: Unlike basic metadata logging, the analyzer directly synchronizes and injects your selected settings into Windscribe's core engine:
    - **Amnezia Presets (A through J)**: Decrypts and injects `AmneziawgPreset` directly into Windscribe's Qt `SimpleCrypt` engine storage:
      - **Iran Profiles**: `J - Iran Junk Packets`, `I - UAE and Iran Legacy`, `H - Iran 26 May 2026`.
      - **Russia Profiles**: `A - No Junk Russia Primary`, `B - No Junk Russia Alt`, `C - With Junk Russia Primary`, `D - With Junk Russia Alt`, `G - Popular Russia Website with Junk`.
      - **General Baseline**: `E - Baseline No Junk`, `F - Baseline With Junk`.
    - **Custom SNI Domain**: Injects `CustomSniDomain` for Stealth and WStunnel protocols to customize TLS SNI headers for deep packet inspection evasion.
    - **Server Routing**: Dynamically toggles `ServerRoutingMethod` between `Auto` (0), `Regular` (1), and `Alternate` (2).
    - **Large TLS Padding**: Injects `ws-stealth-extra-tls-padding` into Windscribe's `windscribe_extra.conf`, dynamically recognized via Windscribe's real-time `FileChangeWatcher`.
  - **Verification in Windscribe Logs**: You can inspect `%LOCALAPPDATA%\Windscribe\Windscribe2\client.log` (Windows) or `~/.config/Windscribe/client.log` (Linux) to verify live injection:
    ```json
    {"mod": "conn", "msg": "Using protocol tweaks, preset: \"J - Iran Junk Packets\""}
    {"mod": "conn", "msg": "Added 5 I-parameters to OpenVPN config from preset: \"J - Iran Junk Packets\""}
    ```

- **Country & Operator (ISP) Benchmark Tagging**:
  - Tag test batches by country and network provider to analyze operator-specific DPI throttling:
    - **Iran Operators**: `MCI`, `Irancell`, `Rightel`, `Mokhaberat (TCI)`, `Shatel`, `Asiatech`, `Mobinnet`, `Zitel`, `HiWeb`, `Pars Online`, `Pishgaman`, `Fanava`, `Other / Direct`.
    - **Russia Operators**: `Rostelecom`, `MTS`, `Beeline`, `MegaFon`, `Tele2`, `ER-Telecom (Dom.ru)`, `NetByNet`, `Other / Direct`.
    - **China & Global**: Pre-populated profiles for China Telecom/Unicom/Mobile, Starlink, Direct/LAN.
    - **Dynamic Custom Additions**: Users can add any custom country or custom ISP/operator directly through the UI, stored persistently.
  - Selected Country and ISP are stamped across historical database records and included in Column C of Excel audit files.

- **Live Telemetry & Dashboard**:
  - Decoupled modern stat cards with dedicated color-coded badges:
    - **⚡ PING / JITTER**: Millisecond-accurate RTT and jitter latency.
    - **⬇️ DOWNLOAD**: Multi-stream bandwidth in Mbps.
    - **⬆️ UPLOAD**: Transfer rate in Mbps.
    - **📡 STATUS**: Live phase tracking (`Connecting`, `Testing Ping...`, `Testing Speed...`, `Disconnecting`, `Done`, `Idle`).
  - Real-time console log with timestamps, log levels, and auto-scroll control.

- **Automated Color-Coded Excel Quality Reports**:
  - Generates `.xlsx` audit workbooks upon test completion or user pause.
  - **Traffic Light Grading**:
    - 🟢 **Green (Healthy)**: Fast throughput (> 10 Mbps) and low latency (< 150 ms).
    - 🟡 **Yellow (Suboptimal)**: Connected with throttled speed or high jitter.
    - 🔴 **Red (Failed / Blocked)**: Connection timeout, dropped handshake, or zero throughput.
  - Floating toast notification with direct `Open File` action and top header shortcut button.

- **Stateful Session Pause & Resume**:
  - Clicking **STOP** immediately halts testing, disconnects Windscribe, and saves all completed results.
  - Retains queue progress and shows remaining count (`CONTINUE TEST (N LEFT)`) to resume anytime.

- **Embedded SQLite Storage**:
  - Automatically maintains `windscribe_results.db` with schema migrations and legacy data sanitization.

---

## 💻 System Requirements

- Official Windscribe client / CLI installed and signed in separately; availability depends on OS and architecture. The analyzer is not a VPN implementation.
- Windows x64 / ARM64: a compatible Windows version and Microsoft Edge WebView2 runtime.
- macOS Intel / Apple Silicon: a compatible macOS with WebKit. Local ARM64 build and basic scan were demonstrated on Apple M4; other targets require smoke tests.
- Linux x64 / ARM64: GTK3 and WebKitGTK 4.1; packages target Ubuntu 24.04-based environments. Older distro compatibility is not guaranteed.

## 🚀 Installation & Quick Start

### 🪟 Install via Windows Package Manager (Winget) _(Coming Soon)_

> [!NOTE]
> _(Coming Soon)_ The package has been submitted to the official Windows Package Manager repository and is currently undergoing final Microsoft moderation. Once merged, you can install and update directly via:

```powershell
winget install AminDenizer.WindscribeUltraAnalyzer
```

---

### 📦 Manual Download & Installation

Once the new builds have been published, download the matching package from this repository's [Releases](../../releases) page and verify SHA-256 with `checksums.txt`.

| Platform | Architecture          | Package suffix (prefix `windscribe-ultra-tester-`)               |
| -------- | --------------------- | ---------------------------------------------------------------- |
| Windows  | x64 / ARM64           | `windows-{amd64,arm64}-setup.exe` or `windows-{amd64,arm64}.zip` |
| macOS    | Apple Silicon / Intel | `macos-{arm64,amd64}.dmg`                                        |
| macOS    | Universal             | `macos-universal.dmg` or `macos-universal.zip`                   |
| Linux    | x64 / ARM64           | `linux-{amd64,arm64}.deb` or `linux-{amd64,arm64}.tar.gz`        |

On macOS, drag the application from the DMG into Applications. Do not run directly from a read-only DMG. On Windows, run the installer or extract the portable ZIP. On compatible Debian-based Linux, use `sudo apt install ./<package>.deb`; the tarball requires the runtime libraries separately. Launch as a normal user.

> Builds are not publicly publisher-signed/notarized. Review provenance and checksums; do not disable OS security checks. Build success does not verify VPN behavior on every OS/architecture.

Save PNG in Verified Nodes also opens a native save dialog; the existing timestamp-based filename is suggested.

## 📂 Local data & reports

| Data                          | macOS                                               | Windows                                    | Linux                                                           |
| ----------------------------- | --------------------------------------------------- | ------------------------------------------ | --------------------------------------------------------------- |
| SQLite database               | `~/Library/Application Support/Windscribe Analyzer` | `%LOCALAPPDATA%/Windscribe Analyzer`       | `$XDG_DATA_HOME/windscribe-analyzer` (default `~/.local/share`) |
| UI settings (`settings.json`) | same as database                                    | `%APPDATA%/Windscribe Analyzer`            | `$XDG_CONFIG_HOME/windscribe-analyzer` (default `~/.config`)    |
| Cache                         | `~/Library/Caches/Windscribe Analyzer`              | `%LOCALAPPDATA%/Windscribe Analyzer/Cache` | `$XDG_CACHE_HOME/windscribe-analyzer` (default `~/.cache`)      |
| Temporary session reports     | `Reports` inside Cache                              | `Reports` inside Cache                     | `Reports` inside Cache                                          |
| Saved Excel reports           | User-selected path (Documents suggested)            | User-selected path (Documents suggested)   | User-selected path (Documents suggested)                        |

Use the existing **Open Excel** button or **Open File** in the notification to choose where to save the current session workbook and open the saved copy. The default name remains `Windscribe_Results_YYYY-MM-DD_HH-MM-SS.xlsx`. Cancel leaves the report in Cache and saves nothing to the chosen folder. Existing files are not overwritten; choose a different name. Temporary reports may be cleared with Cache. UI settings migrate from the existing WebView localStorage when available. The original Windscribe client settings are separate. No automatic migration of old databases is performed: close both versions, back up the old database and any sidecar files, and copy into the new data directory only if no database exists there. Do not overwrite an active database. Restore a valid backed-up `cached_locations.json` to the new Cache directory if the online list is unavailable. Old caches are not migrated automatically. For SQLite, use a consistent backup (for example SQLite CLI `.backup`) and verify `PRAGMA integrity_check;` before restoring.

## 📖 Usage Workflow

1. **Select Network Country & ISP**: At first launch, confirm your country and provider or skip the prompt. Analyzer remembers either choice. Update the network in the sidebar whenever you switch providers. The next test uses the updated label.
2. **Configure Anti-Censorship** (with Injection off, selected values are report metadata):
   - Enable **Protocol Tweaks**.
   - Select an **Amnezia Config** preset (e.g. `J - Iran Junk Packets`).
   - Select **Server Routing** (`Regular`, `Auto`, or `Alternate`).
   - Optionally toggle **Large TLS Padding**.
   - If testing Stealth or WStunnel, customize the **Custom SNI Domain** as needed.
3. **Select Protocols & Ports**:
   - Use the master checkbox to select all or pick specific protocols and ports.
4. **Choose Server Locations**:
   - Search countries or cities, click `All`, or check individual servers in the tree.
5. **Configure Timeouts**:
   - **Connect Timeout**: Maximum seconds to wait for connection (default: `25s`).
   - **Wait Speed**: Settling delay before speedtest starts (default: `3s`).
6. **Start Testing**:
   - Click **START ANALYZING**.
   - Monitor live ping, jitter, download, and upload speeds.
   - Click **STOP** to pause; click **CONTINUE TEST** to resume.
7. **View Results**:
   - Use the floating toast or top header button to choose where to save the generated session workbook and open the saved copy.

---

## 📊 Excel Report Structure

Exported workbooks contain session measurements and selected settings (not a verified snapshot of applied client settings):

- **Columns**: Timestamp, Country, ISP / Operator, Location, Protocol, Port, SNI Domain, Amnezia Config, Server Routing, Large TLS, Connect Time (s), Ping (ms), Jitter (ms), Download (Mbps), Upload (Mbps), Status.
- **Connection outcomes**: `SUCCESS` indicates a verified connection. `UNVERIFIED` means verification did not complete successfully after a handshake. `TIMEOUT` means the connection deadline expired. For unsuccessful connections, the ping, jitter, download and upload cells are blank.
- **Conditional Highlighting**: Color-coded rows (Green, Yellow, Red) based on latency and throughput thresholds.

---

## 🛠️ Building from Source

### Pinned toolchain

- Go **1.26.11**, Wails CLI **v2.13.0**, Node.js **24.17.0**. The local Go 1.27.4 / Wails 2.13.0 pairing failed type analysis during binding generation; Go 1.26.11 worked.
- macOS: Xcode Command Line Tools; Windows installer: NSIS; Linux: `build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev` (and runtime libs on target machines).

```bash
git clone https://github.com/AminDenizer/Windscribe-Analyzer.git
cd Windscribe-Analyzer
# Select your fork/branch containing these changes before building.
# Ensure go version is 1.26.11, and Node version is 24.17.0.
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
# Add the Go bin directory to PATH in your shell.
go mod download
go mod verify
npm --prefix frontend ci
# Build the assets embedded by Go before running Go tests on a fresh checkout.
npm --prefix frontend run build
```

### Go backend and desktop app

Run these commands from the **repository root**. On macOS with bash or zsh, select the build toolchain in the current shell:

```bash
export GOTOOLCHAIN=go1.26.11
export PATH="$(go env GOROOT)/bin:$(go env GOPATH)/bin:$PATH"
```

| Command                              | Purpose                                                                                                                                       |
| ------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------- |
| `go test ./...`                      | Run backend tests on macOS or Windows. On Linux with WebKitGTK 4.1 use `go test -tags webkit2_41 ./...`.                                      |
| `wails dev`                          | Start the full desktop app with the Go backend, native bindings and Vite development server. Use this for VPN and native file-dialog testing. |
| `wails build -platform darwin/arm64` | Build the Apple Silicon application bundle in `build/bin/` on macOS.                                                                          |

### Frontend and formatting commands

Run these commands from the **repository root**. If your terminal is already in `frontend/`, omit `--prefix frontend`.

| Command                             | Purpose                                                                                    |
| ----------------------------------- | ------------------------------------------------------------------------------------------ |
| `npm --prefix frontend ci`          | Install the frontend dependencies from the lockfile.                                       |
| `npm --prefix frontend run dev`     | Start Vite for browser-side UI development. Features that call Go require the desktop app. |
| `npm --prefix frontend run build`   | Build the production web assets in `frontend/dist/`.                                       |
| `npm --prefix frontend run preview` | Serve the last frontend build locally after running the build command.                     |

### Repository formatting

From the repository root, run `npm --prefix frontend ci` once to install the pinned Prettier version. Use `npm run format:check` to check the project or `npm run format:fix` to format it. Prettier uses the root `.prettierrc` for supported files, including frontend code, Markdown, YAML and JSON. Go files use the installed Go toolchain’s `gofmt`. The commands require a POSIX shell and `find` (on Windows, use Git Bash with its tools on PATH). Review the working-tree diff before staging.

### Other release targets

Windows: `wails build -clean -platform windows/amd64 -nsis` (or `windows/arm64` on the matching runner). Linux: `go test -tags webkit2_41 ./...` and `wails build -clean -platform linux/amd64 -tags webkit2_41` (or `linux/arm64`). Output: `build/bin/`.

GitHub Actions: manually run **Multi-Platform Build and Release** on a branch to obtain seven target artifacts. A `vMAJOR.MINOR.PATCH` tag produces a draft release only after all builds succeed. Review all packages before publishing. Before publishing, smoke-test each package on its target architecture, including save/cancel for Excel and PNG, persistence after restart, and a small real VPN scan.

---

## ❓ FAQ

- **How does the tool communicate with Windscribe?**  
  It runs the official client’s native CLI in background worker processes: `windscribe-cli` on macOS and Linux, and `windscribe-cli.exe` on Windows.
- **Why is Custom SNI enabled only for Stealth and WStunnel?**  
  SNI domain fronting is an obfuscation feature specific to TLS-wrapped protocols (Stealth and WStunnel).
- **Does it require administrative privileges?**  
  Standard user privileges are sufficient. If your Windows TAP/Wintun adapter requires elevation, run as Administrator.

---

## ⚠️ Legal & Usage Disclaimer

**Please read this disclaimer carefully before using this software:**

1. **Independent Project**: This application is an **unofficial, community-developed, open-source utility**. It is **NOT** affiliated with, endorsed by, sponsored by, or certified by **Windscribe Limited**, its parent company, or its subsidiaries.
2. **"AS IS" & No Warranty**: This software is provided _"as is"_ and _"as available"_, without any warranties or guarantees of any kind, whether express, statutory, or implied, including, without limitation, any warranties of merchantability, fitness for a particular purpose, non-infringement, reliability, or uninterrupted operation.
3. **User Responsibility & Assumption of Risk**:
   - Use of this software is entirely at your own discretion and risk.
   - You are solely responsible for compliance with Windscribe's Terms of Service, Acceptable Use Policies, and all applicable local and international laws and regulations.
   - The authors, contributors, and maintainers of this project accept **no liability or responsibility** for any account bans, suspensions, bandwidth consumption, data overage charges, ISP actions, system freezes, network disconnections, or any direct, indirect, incidental, special, or consequential damages resulting from the use or inability to use this software.

---

## 📄 License

This project is licensed under the **MIT License** - see the [LICENSE](LICENSE) file for details.
