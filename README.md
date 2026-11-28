# 听风便笺 WingMemo

> [English](README.en-US.md)

WingMemo（听风便笺）是一款轻量、本地优先的桌面端 Markdown 便笺应用，使用 **Go + Wails v3** 构建，前端为原生 JavaScript（Vite 打包）。数据全部以纯文本 `.md` 文件存放在本地，无账号、无云端、无数据库，开箱即用。

支持多窗口 / 单窗口多标签、系统托盘、全局快捷键一键新建、图片粘贴、全文搜索、Markdown 导出，以及中文 / 英文界面切换。

![WingMemo 界面截图](wingmemo.png)

---

## 功能特性

- 📝 **块级 Markdown 编辑**：每篇便笺由一个或多个内容块组成，支持独立增删改；便笺可自定义背景色。
- 🗂️ **目录管理**：在数据目录下自由创建 / 重命名 / 移动 / 删除目录与便笺，左侧树状浏览。
- 🖼️ **图片粘贴**：直接粘贴剪贴板图片（PNG / JPG / GIF / SVG / WebP / BMP），自动保存到便笺同级 `assets/` 目录，并清理未引用的图片。
- 🔍 **全文搜索**：按关键词搜索所有便笺内容。
- 🪟 **多窗口 / 单窗口**：`SINGLE_WINDOW=false` 时每条便笺独立窗口；`true` 时单窗口多标签。
- 📥 **多种文件预览**：除 `.md` 可编辑外，`.ipynb` / `.pdf` / `.html` / 图片可在便笺中只读预览。
- 📤 **导出 Markdown**：一键导出当前便笺为标准 Markdown。
- 🔕 **系统托盘**：最小化到托盘，双击托盘图标恢复主窗口。
- ⌨️ **全局快捷键**：默认 `Win+Shift+N` 全局新建便笺（可在配置中修改）。
- 📌 **窗口置顶 / 紧凑模式**：窗口可始终置顶，主列表支持紧凑显示。
- 🌐 **国际化**：内置简体中文 / 英文，可通过 `lang/` 目录扩展任意语言。

---

## 技术栈

| 层 | 技术 | 说明 |
|----|------|------|
| 后端 | Go 1.26+ | 业务逻辑、文件读写、托盘、全局快捷键 |
| 桌面框架 | [Wails v3](https://v3.wails.io/) v3.0.0 | Go 与 WebView 互通，跨平台 |
| 前端 | 原生 JavaScript + Vite 8 | 单文件 `index.html` + `src/main.js`，打包进 `frontend/dist/` |
| 运行时（Windows） | WebView2 | Win10/11 一般已内置 |

前端产物通过 `//go:embed all:frontend/dist` 编译进二进制，发布时只需单个 exe。

---

## 环境要求

从源码编译需要：

- **Go** ≥ 1.26（`go.mod` 声明 `go 1.26.0`）
- **Node.js** ≥ 18（用于构建前端；推荐 LTS）
- **wails3 CLI** v3.x
- **Windows 10/11** 且已安装 [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)（Win10/11 通常自带）

> 仅运行已编译好的 `wmenu.exe` 不需要 Go / Node。

安装 wails3 CLI：

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

确保 `go env GOPATH` 下的 `bin` 目录已加入 `PATH`，然后验证：

```powershell
wails3 version
wails3 doctor
```

`wails3 doctor` 会检查 Go / Node / npm / WebView2 等是否就绪。

---

## 下载项目

```powershell
git clone https://github.com/windwingtech/wingmemo.git
cd wingmemo
```

---

## 配置说明

首次运行时，程序会在 **可执行文件同级目录** 自动生成 `.env` 配置文件（注释随当前语言本地化）。修改后需**重启程序**生效。

| 配置项 | 说明 | 默认值 | 影响 |
|--------|------|--------|------|
| `LOCALE` | 界面语言，可选 `zh-CN` / `en-US`；在 `lang/` 放入对应文件可扩展 | `zh-CN` | 界面文字、生成的 `.env` / 指南便笺语言 |
| `SINGLE_WINDOW` | `true` 单窗口多标签；`false` 每条便笺独立窗口 | `false` | 窗口行为 |
| `DATA_DIR` | 数据存放目录；留空则用 exe 同级 `data/`，支持绝对路径如 `D:\MyDiaryData` | 空 | 便笺与图片的存储位置 |
| `WINDOW_ALWAYS_ON_TOP` | 窗口是否始终置顶 | `false` | 主/便笺窗口层级 |
| `MINIMIZE_TO_TRAY` | `true` 最小化时隐藏到托盘（任务栏不可见）；`false` 正常最小化 | `false` | 最小化行为 |
| `DIR_FILTER` | 目录过滤，支持通配符 `*` `?`，多个用逗号分隔，如 `*.git, temp*`；留空显示全部 | 空 | 列表中隐藏匹配目录 |
| `FILE_FILTER` | 文件过滤（仅 `.md`），规则同上，如 `draft_*.md`；留空显示全部 | 空 | 列表中隐藏匹配文件 |
| `HOTKEY_NEW_MEMO` | 新建便笺全局快捷键，支持 `Win` `Ctrl` `Alt` `Shift`，如 `Win+Shift+N` | `Win+Shift+N` | 全局热键 |
| `COMPACT_MODE` | 主界面紧凑模式 | `false` | 列表卡片密度 |
| `ADDITIONAL_BROWSER_ARGS` | WebView2 启动参数，逗号分隔；通常无需修改 | 见下 | 浏览器内核行为 |

`ADDITIONAL_BROWSER_ARGS` 默认值：

```
--disable-gpu,--disable-software-rasterizer,--disable-dev-shm-usage,--disable-background-networking,--disable-component-update,--disable-sync
```

> 置空（写 `ADDITIONAL_BROWSER_ARGS=`）表示清空所有参数。

---

## 编译

### 1. 安装依赖

```powershell
# 后端依赖
go mod tidy

# 前端依赖
cd frontend
npm install
cd ..
```

### 2. 开发模式（热重载）

```powershell
wails3 dev
```

等价于 `wails3 dev -config ./build/config.yml -port 9245`，前后端改动均会自动热重载。

### 3. 生产构建

#### 方式 A：一键脚本（Windows，推荐日常快速构建）

项目根目录提供了 [build.bat](build.bat)，自动完成「生成 Windows 资源（图标 + manifest）→ 带 `-s -w -H windowsgui` 编译 → 输出 `wmenu.exe`」：

```powershell
.\build.bat
```

产物：项目根目录下的 `wmenu.exe`（已带图标、无控制台黑框、体积已裁剪）。

> ⚠️ `build.bat` 假定前端 `frontend/dist/` 已构建。首次拉取或前端改动后，请先执行 `cd frontend && npm run build`，或直接用下面的方式 B（Wails 官方流程会自动构建前端）。

#### 方式 B：Wails 官方流程（完整构建，推荐发布用）

```powershell
wails3 task build
```

产物：`bin/wingmemo.exe`（由 [build/windows/Taskfile.yml](build/windows/Taskfile.yml) 定义，会先构建前端、生成 syso、带 `-H windowsgui` 编译，构建后清理临时 syso）。

#### 方式 C：手动 go build（需要图标 / 无黑框时）

裸 `go build` 不会嵌入图标，且默认弹出控制台窗口。若需手动构建：

```powershell
# 1. 先生成含图标的 Windows 资源文件（在 build/ 目录下执行）
cd build
wails3 generate syso -arch amd64 -icon windows/icon.ico -manifest windows/wails.exe.manifest -info windows/info.json -out ../wails_windows_amd64.syso
cd ..

# 2. 编译（-o 指定输出名；-s -w 裁剪体积；-H windowsgui 消除黑框）
go build -ldflags="-s -w -H windowsgui" -o wmenu.exe .
```

`wails_windows_amd64.syso` 留在项目根目录后，后续裸 `go build` 也会自动带上图标。

---

## 安装与运行

本程序为绿色软件，**无需安装**。将编译得到的 `wmenu.exe`（或 `bin/wingmemo.exe`）放到任意目录，双击运行即可。

首次运行会在 exe 同级目录自动生成：

- `.env` — 配置文件
- `data/` — 数据目录（内含一篇入门指南便笺）
- `lang/` — 语言文件目录（`zh-CN.json` / `en-US.json`，可编辑覆盖或新增语言）

命令行启动参数：

```powershell
.\wmenu.exe          # 正常启动，显示主窗口
.\wmenu.exe --new    # 启动并新建一篇便笺
.\wmenu.exe --last   # 启动并打开最近修改的便笺
```

程序为**单实例**：重复启动时，参数会传递给已运行的实例（如再次 `--new` 会在已运行程序里新建便笺）。

---

## 使用指南

- **新建便笺**：主窗口点「新建」，或按全局快捷键 `Win+Shift+N`。
- **编辑**：便笺内容为 Markdown，支持粘贴图片；可设置背景色。
- **目录操作**：左侧面板右键 / 按钮创建目录，拖拽或菜单移动便笺与目录。
- **搜索**：主窗口顶部搜索框输入关键词，实时过滤。
- **托盘**：关闭或最小化后主程序驻留托盘；双击托盘图标恢复，托盘菜单可「打开主窗口 / 退出」。
- **置顶 / 紧凑模式**：在 `.env` 中设置 `WINDOW_ALWAYS_ON_TOP=true` / `COMPACT_MODE=true`，重启生效。

---

## 切换语言

界面语言由 `.env` 中的 `LOCALE` 控制：

1. 打开 exe 同级目录下的 `.env`；
2. 修改 `LOCALE`：
   ```
   LOCALE=en-US   # 英文
   # 或
   LOCALE=zh-CN   # 简体中文（默认）
   ```
3. **重启程序**生效。

### 扩展 / 自定义语言

程序启动时会把内置的 `lang/zh-CN.json` 和 `lang/en-US.json` 写出到 exe 同级 `lang/` 目录（已存在则不覆盖）。你可以：

- **修改现有翻译**：直接编辑 `lang/zh-CN.json` 或 `lang/en-US.json`，外部文件会覆盖内嵌默认值。
- **新增语言**：在 `lang/` 下放入如 `lang/ja-JP.json`（键名与现有文件对齐），然后把 `.env` 的 `LOCALE` 改为 `ja-JP`，重启即可。

> 首次运行在 `data/` 中生成的「入门指南」便笺是按当时语言一次性写入的，切换语言后**不会自动重生成**。如需另一语言的指南，删除该指南便笺后重启即可重新生成。

---

## 数据格式

所有便笺都是数据目录下的纯文本 `.md` 文件，结构如下：

```markdown
---
background-color: #fff8e1
---

---block---
id: 17f0a1b2c3d4e5f6
created_time: 2026-01-02 15:04
modified_time: 2026-01-02 15:04
---block---
# 标题

这是第一个内容块，支持 **Markdown**。

---block---
id: 17f0a1b2c3d4e5f7
created_time: 2026-01-02 15:05
modified_time: 2026-01-02 15:06
---block---
第二个块。图片引用相对路径：

![图片](assets/img_17f0a1b2c3d4e5f8.png)
```

- 顶部 `---` 包裹的是文件元数据（目前含 `background-color`）。
- 每个内容块由 `---block---` 包裹的元数据（`id` / `created_time` / `modified_time`）与正文组成。
- 单块便笺可以没有 `---block---` 标记，整段正文视为一个块，仍兼容普通 Markdown 阅读器。
- 图片存放在便笺**所在目录**的 `assets/` 子目录，引用为相对路径 `assets/xxx.png`。

> 数据完全本地、纯文本，可直接用任意编辑器 / Git 管理与迁移。把整个 `data/` 目录复制走即完成备份。

---

## 项目结构

```
wingmemo/
├── main.go              # 程序入口：窗口、托盘、全局快捷键、资源服务
├── config.go            # .env 配置加载与默认值
├── i18n.go              # 国际化：内嵌 + 外部 lang 文件叠加
├── diaryservice.go      # 核心服务：便笺增删改查、搜索、图片、导出
├── diaryfile.go         # .md 文件解析与序列化（块格式）
├── windowmanager.go     # 多窗口管理
├── models.go            # 数据模型
├── lang/                # 内置语言文件（编译进二进制）
│   ├── zh-CN.json
│   └── en-US.json
├── build.bat            # Windows 一键构建脚本
├── frontend/
│   ├── index.html       # 前端页面
│   ├── src/main.js      # 前端逻辑
│   └── dist/            # Vite 构建产物（被 go:embed 嵌入）
├── build/
│   ├── config.yml       # Wails 构建配置
│   └── windows/         # Windows 图标、manifest、版本信息、NSIS 安装包脚本
├── go.mod
└── Taskfile.yml         # Wails 任务入口（wails3 task build / dev）
```

---

## 常见问题

**Q：编译出的 exe 没有图标、且运行时弹出黑色控制台窗口？**
A：这是因为用了裸 `go build`。Go 不会自动嵌入 `.ico`，且默认子系统是控制台。请用 `.\build.bat` 或 `wails3 task build` 构建（会生成 `.syso` 嵌入图标并加 `-H windowsgui`），或参考「编译 → 方式 C」手动处理。

**Q：构建成功了，但 exe 不见了 / 被杀软删除？**
A：未签名的 Go 编译产物可能被 Windows Defender 或其他安全软件误报隔离。可将项目目录加入 Defender 排除项（病毒和威胁防护 → 管理设置 → 添加或删除排除项），正式发布时建议对 exe 做代码签名。

**Q：运行时提示缺少 WebView2？**
A：安装 [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) 即可。Win10/11 一般已内置。

**Q：改了 `.env` 不生效？**
A：`.env` 只在启动时读取，修改后请**重启程序**。确认编辑的是 **exe 同级目录** 下的 `.env`（开发模式 `wails3 dev` 时是项目根目录）。

**Q：换语言后入门指南还是旧语言？**
A：指南便笺是首次运行按当时语言生成的，切换语言后不会自动重写。删除 `data/` 中的指南便笺后重启，会按新语言重新生成。
