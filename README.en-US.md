# WingMemo

> [简体中文](README.md)

WingMemo is a lightweight, **local-first** desktop Markdown note app built with **Go + Wails v3** (frontend in vanilla JavaScript bundled by Vite). All your notes are stored as plain-text `.md` files on your own disk — no account, no cloud, no database. It just works.

It supports multiple windows (or a single window with tabs), a system tray, a global hotkey to create a note instantly, image pasting, full-text search, Markdown export, and a switchable Chinese / English UI.

![WingMemo screenshot](wingmemo.png)

---

## Features

- 📝 **Block-based Markdown editing** — each note is made of one or more content blocks that can be added/removed/edited independently; notes can have a custom background color.
- 🗂️ **Folder management** — create / rename / move / delete folders and notes under the data directory, browsed in a tree on the left.
- 🖼️ **Image pasting** — paste clipboard images directly (PNG / JPG / GIF / SVG / WebP / BMP); they are auto-saved to an `assets/` folder next to the note, and unreferenced images are cleaned up.
- 🔍 **Full-text search** — search across all note content by keyword.
- 🪟 **Multi-window / single-window** — with `SINGLE_WINDOW=false` each note gets its own window; with `true` notes open as tabs in one window.
- 📥 **Multi-format preview** — `.md` is editable; `.ipynb`, `.pdf`, `.html`, and images can be previewed read-only inside a note.
- 📤 **Markdown export** — export the current note to standard Markdown.
- 🕹️ **System tray** — minimize to tray; double-click the tray icon to restore the main window.
- ⌨️ **Global hotkey** — `Win+Shift+N` by default creates a new note globally (configurable).
- 📌 **Always-on-top / compact mode** — keep windows on top, and use a denser list layout.
- 🌐 **i18n** — ships with Simplified Chinese and English; extend to any language via the `lang/` folder.

---

## Tech Stack

| Layer | Technology | Notes |
|-------|-----------|-------|
| Backend | Go 1.26+ | Business logic, file I/O, tray, global hotkeys |
| Desktop framework | [Wails v3](https://v3.wails.io/) v3.0.0 | Go ↔ WebView bridge, cross-platform |
| Frontend | Vanilla JavaScript + Vite 8 | Single `index.html` + `src/main.js`, bundled into `frontend/dist/` |
| Runtime (Windows) | WebView2 | Usually preinstalled on Win10/11 |

The frontend build is embedded into the binary via `//go:embed all:frontend/dist`, so distribution is a single exe.

---

## Prerequisites

To build from source you need:

- **Go** ≥ 1.26 (`go.mod` declares `go 1.26.0`)
- **Node.js** ≥ 18 (for the frontend build; LTS recommended)
- **wails3 CLI** v3.x
- **Windows 10/11** with the [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) installed (usually preinstalled on Win10/11)

> Running a prebuilt `wmenu.exe` does **not** require Go or Node.

Install the wails3 CLI:

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

Make sure the `bin` directory under `go env GOPATH` is on your `PATH`, then verify:

```powershell
wails3 version
wails3 doctor
```

`wails3 doctor` checks that Go, Node, npm, WebView2, etc. are ready.

---

## Download

```powershell
git clone https://github.com/windwingtech/wingmemo.git
cd wingmemo
```

---

## Configuration

On first run, the app auto-generates a `.env` file **next to the executable** (comments are localized to the current language). Changes take effect only after **restarting the app**.

| Key | Description | Default | Effect |
|-----|-------------|---------|--------|
| `LOCALE` | UI language: `zh-CN` or `en-US`; drop a matching file into `lang/` to extend | `zh-CN` | UI text; language of generated `.env` / guide note |
| `SINGLE_WINDOW` | `true` = single window with tabs; `false` = one window per note | `false` | Window behavior |
| `DATA_DIR` | Data directory; empty → `data/` next to the exe; absolute paths supported, e.g. `D:\MyDiaryData` | empty | Where notes and images are stored |
| `WINDOW_ALWAYS_ON_TOP` | Keep windows always on top | `false` | Window z-order |
| `MINIMIZE_TO_TRAY` | `true` = hide to tray on minimize (invisible in taskbar); `false` = normal minimize | `false` | Minimize behavior |
| `DIR_FILTER` | Folder filter; wildcards `*` `?` supported, comma-separated, e.g. `*.git, temp*`; empty = show all | empty | Hides matching folders in the list |
| `FILE_FILTER` | File filter (`.md` only); same rules, e.g. `draft_*.md`; empty = show all | empty | Hides matching files in the list |
| `HOTKEY_NEW_MEMO` | Global hotkey for a new note; supports `Win` `Ctrl` `Alt` `Shift`, e.g. `Win+Shift+N` | `Win+Shift+N` | Global hotkey |
| `COMPACT_MODE` | Compact layout for the main list | `false` | List card density |
| `ADDITIONAL_BROWSER_ARGS` | WebView2 launch arguments, comma-separated; usually no need to change | see below | Browser engine behavior |

Default `ADDITIONAL_BROWSER_ARGS`:

```
--disable-gpu,--disable-software-rasterizer,--disable-dev-shm-usage,--disable-background-networking,--disable-component-update,--disable-sync
```

> Set it to empty (`ADDITIONAL_BROWSER_ARGS=`) to clear all arguments.

---

## Build

### 1. Install dependencies

```powershell
# Backend
go mod tidy

# Frontend
cd frontend
npm install
cd ..
```

### 2. Development mode (hot reload)

```powershell
wails3 dev
```

Equivalent to `wails3 dev -config ./build/config.yml -port 9245`; both frontend and backend changes hot-reload.

### 3. Production build

#### Option A: One-click script (Windows, recommended for quick rebuilds)

The project root ships [build.bat](build.bat), which automates "generate Windows resources (icon + manifest) → build with `-s -w -H windowsgui` → output `wmenu.exe`":

```powershell
.\build.bat
```

Output: `wmenu.exe` in the project root (icon embedded, no console window, size stripped).

> ⚠️ `build.bat` assumes `frontend/dist/` is already built. After a fresh clone or frontend changes, run `cd frontend && npm run build` first, or use Option B below (the official Wails flow builds the frontend automatically).

#### Option B: Official Wails flow (full build, recommended for releases)

```powershell
wails3 task build
```

Output: `bin/wingmemo.exe` (defined in [build/windows/Taskfile.yml](build/windows/Taskfile.yml); it builds the frontend, generates the syso, compiles with `-H windowsgui`, then cleans up the temporary syso).

#### Option C: Manual `go build` (when you need an icon / no console)

A bare `go build` does not embed the icon and opens a console window. To build manually:

```powershell
# 1. Generate the Windows resource file containing the icon (run inside build/)
cd build
wails3 generate syso -arch amd64 -icon windows/icon.ico -manifest windows/wails.exe.manifest -info windows/info.json -out ../wails_windows_amd64.syso
cd ..

# 2. Compile (-o sets the output name; -s -w strips debug info; -H windowsgui hides the console)
go build -ldflags="-s -w -H windowsgui" -o wmenu.exe .
```

Once `wails_windows_amd64.syso` exists in the project root, a bare `go build` will also pick up the icon automatically.

---

## Install & Run

The app is **portable** — no installation needed. Place the compiled `wmenu.exe` (or `bin/wingmemo.exe`) in any folder and double-click to run.

On first run, the following are created next to the exe:

- `.env` — configuration file
- `data/` — data directory (contains a getting-started guide note)
- `lang/` — language files (`zh-CN.json` / `en-US.json`, editable / extendable)

Command-line launch arguments:

```powershell
.\wmenu.exe          # normal launch, shows the main window
.\wmenu.exe --new    # launch and create a new note
.\wmenu.exe --last   # launch and open the most recently modified note
```

The app is **single-instance**: repeated launches pass their arguments to the running instance (e.g. another `--new` creates a note in the already-running app).

---

## Usage

- **Create a note**: click "New" in the main window, or press the global hotkey `Win+Shift+N`.
- **Edit**: note content is Markdown; paste images; set a background color.
- **Folders**: use the left panel (right-click / buttons) to create folders, and drag or menu items to move notes and folders.
- **Search**: type a keyword in the top search box to filter in real time.
- **Tray**: the app stays in the tray when closed/minimized; double-click the tray icon to restore; the tray menu offers "Open main window / Quit".
- **Always-on-top / compact mode**: set `WINDOW_ALWAYS_ON_TOP=true` / `COMPACT_MODE=true` in `.env` and restart.

---

## Switching Language

The UI language is controlled by `LOCALE` in `.env`:

1. Open `.env` next to the executable;
2. Change `LOCALE`:
   ```
   LOCALE=en-US   # English
   # or
   LOCALE=zh-CN   # Simplified Chinese (default)
   ```
3. **Restart the app** to apply.

### Extend / customize a language

On startup the app writes the bundled `lang/zh-CN.json` and `lang/en-US.json` to the `lang/` folder next to the exe (existing files are never overwritten). You can:

- **Edit existing translations**: modify `lang/zh-CN.json` or `lang/en-US.json` directly; external files override the embedded defaults.
- **Add a new language**: drop a file such as `lang/ja-JP.json` into `lang/` (keep the same keys as the existing files), then set `LOCALE=ja-JP` in `.env` and restart.

> The "getting-started" guide note generated in `data/` on first run is written once in the language active at that time. It is **not** regenerated automatically after switching languages. To get the guide in another language, delete that guide note and restart.

---

## Data Format

Every note is a plain-text `.md` file under the data directory, structured as:

```markdown
---
background-color: #fff8e1
---

---block---
id: 17f0a1b2c3d4e5f6
created_time: 2026-01-02 15:04
modified_time: 2026-01-02 15:04
---block---
# Title

This is the first content block, supporting **Markdown**.

---block---
id: 17f0a1b2c3d4e5f7
created_time: 2026-01-02 15:05
modified_time: 2026-01-02 15:06
---block---
Second block. Images use a relative path:

![image](assets/img_17f0a1b2c3d4e5f8.png)
```

- The top `---` block is file metadata (currently `background-color`).
- Each content block has `---block---`-delimited metadata (`id` / `created_time` / `modified_time`) followed by its body.
- A single-block note may omit the `---block---` markers; the whole body is treated as one block and stays compatible with ordinary Markdown readers.
- Images are stored in an `assets/` subfolder **of the note's own directory**, referenced as relative paths `assets/xxx.png`.

> Data is fully local and plain text — manage and migrate it with any editor or Git. Copy the whole `data/` directory to back up.

---

## Project Structure

```
wingmemo/
├── main.go              # Entry point: windows, tray, global hotkeys, asset serving
├── config.go            # .env loading and defaults
├── i18n.go              # i18n: embedded defaults + external lang/ overlay
├── diaryservice.go      # Core service: note CRUD, search, images, export
├── diaryfile.go         # .md parsing and serialization (block format)
├── windowmanager.go     # Multi-window management
├── models.go            # Data models
├── lang/                # Bundled language files (compiled into the binary)
│   ├── zh-CN.json
│   └── en-US.json
├── build.bat            # Windows one-click build script
├── frontend/
│   ├── index.html       # Frontend page
│   ├── src/main.js      # Frontend logic
│   └── dist/            # Vite build output (embedded via go:embed)
├── build/
│   ├── config.yml       # Wails build configuration
│   └── windows/         # Windows icon, manifest, version info, NSIS installer script
├── go.mod
└── Taskfile.yml         # Wails task entry (wails3 task build / dev)
```

---

## FAQ

**Q: The compiled exe has no icon and shows a black console window?**
A: That happens with a bare `go build`. Go does not auto-embed `.ico`, and the default subsystem is console. Build with `.\build.bat` or `wails3 task build` (which generate `.syso` to embed the icon and add `-H windowsgui`), or follow "Build → Option C" to do it manually.

**Q: Build succeeded but the exe disappeared / was deleted by antivirus?**
A: Unsigned Go binaries are sometimes false-flagged and quarantined by Windows Defender or other security software. Add the project folder to Defender exclusions (Virus & threat protection → Manage settings → Add or remove exclusions), or code-sign the exe for release.

**Q: It says WebView2 is missing on launch?**
A: Install the [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/). Win10/11 usually ships with it.

**Q: Editing `.env` has no effect?**
A: `.env` is read only at startup — **restart the app** after editing. Make sure you're editing the `.env` **next to the executable** (in dev mode with `wails3 dev`, that's the project root).

**Q: After switching languages the guide note is still in the old language?**
A: The guide note is generated once on first run in the then-active language and is not rewritten automatically. Delete the guide note in `data/` and restart to regenerate it in the new language.
