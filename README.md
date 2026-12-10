# ⌨️ Keyboard Punch (AutoTyper)

**Turn your phone into a high-speed, undetectable wireless or USB keyboard for your Windows PC or Mac.**

Type or paste text/code on your phone, press **"Start Typing"**, and watch it get typed out on your laptop — character by character, with human-like variance, smart IDE indentation, and bot-evasion mechanisms.

---

## How It Works

```
📱 Phone (4G / 5G Anywhere) ──[Cloudflare Quick Tunnel]──► 💻 Laptop / Mac (Go Native) ──► 🖥️ Active App
📱 Phone (Same Wi-Fi)       ──[Local QR Code (~20ms)]────►    Companion Engine             Keystroke Sim
📱 Phone (Android USB)      ──[USB Cable (ADB Reverse)]──►    (Zero Dependencies)
```

1. The **native companion engine** runs silently on your Windows PC (System Tray Ghost Mode) or macOS.
2. Connect using any of the 3 modes:
   - **🌐 Anywhere / 4G / 5G (Cloudflare Tunnel):** Automatic encrypted reverse tunnel — works even when phone is on cellular data or another Wi-Fi network, with zero router setup.
   - **📶 Same Wi-Fi / Hotspot QR Code:** Instant ~20ms pairing over local Wi-Fi or Personal Hotspot.
   - **🔌 USB Cable (ADB Reverse):** Instant tethered connection with no network required.
3. Open the web app on your phone → enter or paste code → click **"Start Typing"**.
4. Keystrokes are realistically simulated into your active window (VS Code, Cursor, LeetCode, Google Docs, terminal, or remote desktop).

---

## 🚀 Quick Start

Download the latest binary for your OS from the **[Releases](https://github.com/aditya-s45/autotyper/releases)** page:

### Windows (`autotyper.exe`)
1. Download **`autotyper.exe`** from [Releases](https://github.com/aditya-s45/autotyper/releases) and double-click it.
   - Runs quietly in your **System Tray** near the clock (zero flashing terminal windows).
2. Open **`http://localhost:8080/pair.html`** (or right-click the tray icon → **"📱 Pair Phone"**).
3. Choose **📶 Same Wi-Fi** or **🌐 Anywhere / 4G / 5G**, scan the QR code with your phone camera, and start typing!

### macOS (`autotyper-darwin-arm64` / `autotyper-darwin-amd64`)
- **Apple Silicon (M1 / M2 / M3 / M4):** Download `autotyper-darwin-arm64`
- **Intel Mac:** Download `autotyper-darwin-amd64`

1. Open Terminal in your Downloads folder and make it executable:
   ```bash
   chmod +x autotyper-darwin-arm64
   xattr -dr com.apple.quarantine autotyper-darwin-arm64
   ./autotyper-darwin-arm64
   ```
   *(Replace `arm64` with `amd64` on Intel Macs.)*
2. It will automatically open **`http://localhost:8080/pair.html`** in your browser.
3. **Important (First-Time Permission):** Go to **System Settings → Privacy & Security → Accessibility** and allow **Terminal** (or `autotyper`) so macOS permits simulated keystrokes.

### USB Cable Fallback (Android ADB Reverse)
1. Turn on **USB Debugging** on your phone (*Settings → Developer Options → USB Debugging*).
2. Connect your phone via USB cable and launch AutoTyper.
3. Open Chrome on your phone to `http://localhost:8080`.

---

## 🛠️ Building From Source (Developers)

The companion engine is written in **Go** for native performance, zero-dependency distribution, and minimal binary size.

```bash
# 1. Clone the repository
git clone https://github.com/aditya-s45/autotyper.git
cd autotyper

# 2. Build for Windows (Ghost / Tray Mode, no console window)
go build -ldflags="-s -w -H=windowsgui" -o dist/autotyper.exe .

# 3. Build for macOS (Apple Silicon & Intel)
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o dist/autotyper-darwin-arm64 .
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o dist/autotyper-darwin-amd64 .
```

---

## ✨ Features

- **🌐 Anywhere / 4G / 5G Remote Pairing** — Built-in Cloudflare Quick Tunnel (`cloudflared`) auto-downloads and creates an encrypted HTTPS/WSS tunnel in ~3 seconds.
- **📶 Zero-Cable Wi-Fi / QR Code Pairing** — Instant pairing over local Wi-Fi or phone hotspot with a 2-tab pairing dashboard (`/pair.html`).
- **👻 Ghost / Headless Mode (Windows)** — Silent System Tray operation (`-H=windowsgui`) with `CREATE_NO_WINDOW` subprocess execution and a single-instance mutex.
- **🍎 Native macOS Support** — Cross-platform builds for Apple Silicon (`arm64`) and Intel (`amd64`).
- **🧠 Smart IDE Auto-Indent** — Understands code editors (VS Code, Cursor, LeetCode). Detects colons `:` and braces `{`, lets the IDE auto-indent naturally, and presses `Backspace` when dedenting.
- **⌨️ Realistic Human Key Dwell Time** — Simulates realistic 15–35ms physical key-press dwell times using hardware scancodes (Windows) and System Events (macOS).
- **🛡️ Mouse Corner Failsafe (Windows)** — Emergency abort: slam your mouse into the top-left corner `(0,0)` to instantly abort typing.
- **👻 Human-like Jitter & 🙈 Oops Mode** — Gaussian timing variance plus optional 3% realistic typo-and-backspace simulation.
- **📋 Fast Paste Mode** — Instantly transfers large codebases via the system clipboard (`Ctrl+V` / `Cmd+V`).
- **⚡ Adjustable Speed & Focus Countdown** — 10 to 500 WPM with real-time ETA and focus countdown.

---

## 📁 Project Structure

```
autotyper/
├── main.go              ← Core HTTP/WS server, typing engine & IDE indentation
├── network.go           ← Local IP detection & dynamic QR code generator
├── tunnel.go            ← Cross-platform Cloudflare Quick Tunnel manager
├── platform_windows.go  ← Win32 SendInput, mutex, silentCmd & mouse failsafe
├── platform_darwin.go   ← macOS System Events typing, flock & clipboard paste
├── tray.go              ← Windows System Tray menu (Shell_NotifyIconW)
├── tray_darwin.go       ← macOS startup browser launcher
├── go.mod / go.sum      ← Go module definitions
├── app/                 ← Embedded Web UI (served directly from the binary)
│   ├── index.html       ← Main frontend interface with in-app QR modal
│   ├── pair.html        ← 2-tab pairing page (Same Wi-Fi vs Anywhere 4G/5G)
│   ├── style.css        ← Glassmorphism dark theme styling
│   └── app.js           ← WebSocket client (ws/wss) & mobile state manager
└── dist/                ← Compiled release binaries
```

---

## 📄 License

MIT License — feel free to use, modify, and contribute!
