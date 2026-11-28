package main

import (
	"embed"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

// 直接嵌入托盘图标为 []byte
//
//go:embed frontend/dist/wails.png
var trayIcon []byte

func main() {
	startupMode := "list"
	for _, arg := range os.Args[1:] {
		switch arg {
		case "--new":
			startupMode = "new"
		case "--last":
			startupMode = "last"
		}
	}

	exePath, err := os.Executable()
	if err != nil {
		log.Fatal(Tf("error.get_exec_path", err))
	}
	exeDir := filepath.Dir(exePath)
	if strings.HasSuffix(exeDir, "bin") || strings.HasSuffix(exeDir, "bin\\") {
		exeDir = filepath.Dir(exeDir)
	}

	// 先用默认语言初始化 i18n（保证首次生成默认 .env 时注释已本地化）
	InitI18n(exeDir, "")

	cfg, _ := LoadOrCreateConfig(exeDir)

	// 按用户配置切换语言，并叠加加载 可执行文件/lang/ 下的用户语言文件
	InitI18n(exeDir, cfg.Locale)
	// 首次运行把内置默认语言文件写出到 lang/，方便用户查看与扩展（不覆盖已存在文件）
	EnsureLangFiles(exeDir)

	// 确定数据目录
	var dataRoot string
	if cfg.DataDir != "" {
		if filepath.IsAbs(cfg.DataDir) {
			dataRoot = cfg.DataDir
		} else {
			dataRoot = filepath.Join(exeDir, cfg.DataDir)
		}
	} else {
		dataRoot = filepath.Join(exeDir, "data")
	}
	dataRoot = filepath.ToSlash(dataRoot)
	if err := os.MkdirAll(dataRoot, 0755); err != nil {
		log.Fatal(Tf("error.create_data_dir", err))
	}
	guidePath := filepath.Join(dataRoot, T("guide.filename"))
	if _, err := os.Stat(guidePath); os.IsNotExist(err) {
		os.WriteFile(guidePath, []byte(defaultGuideContent()), 0644)
	}

	wm := NewWindowManager()
	wm.SetAlwaysOnTop(cfg.AlwaysOnTop)

	// 1. 先创建 app 实例
	app := application.New(application.Options{
		Name: "memo",
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.wingmemo.windwing",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				wm.HandleSecondInstance(data.Args)
			},
		},
		Assets: application.AssetOptions{
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				isImage := strings.HasSuffix(r.URL.Path, ".png") ||
					strings.HasSuffix(r.URL.Path, ".jpg") ||
					strings.HasSuffix(r.URL.Path, ".jpeg") ||
					strings.HasSuffix(r.URL.Path, ".gif") ||
					strings.HasSuffix(r.URL.Path, ".bmp") ||
					strings.HasSuffix(r.URL.Path, ".svg") ||
					strings.HasSuffix(r.URL.Path, ".webp")
				isPDF := strings.EqualFold(filepath.Ext(r.URL.Path), ".pdf")
				isHTML := strings.HasSuffix(strings.ToLower(r.URL.Path), ".html") ||
					strings.HasSuffix(strings.ToLower(r.URL.Path), ".htm")
				// HTML 页面内联引用的本地样式 / 脚本，一并允许访问
				isWebAsset := isHTML ||
					strings.HasSuffix(strings.ToLower(r.URL.Path), ".css") ||
					strings.HasSuffix(strings.ToLower(r.URL.Path), ".js")

				setImageMIME := func() {
					switch {
					case strings.HasSuffix(r.URL.Path, ".png"):
						w.Header().Set("Content-Type", "image/png")
					case strings.HasSuffix(r.URL.Path, ".jpg"), strings.HasSuffix(r.URL.Path, ".jpeg"):
						w.Header().Set("Content-Type", "image/jpeg")
					case strings.HasSuffix(r.URL.Path, ".gif"):
						w.Header().Set("Content-Type", "image/gif")
					case strings.HasSuffix(r.URL.Path, ".bmp"):
						w.Header().Set("Content-Type", "image/bmp")
					case strings.HasSuffix(r.URL.Path, ".svg"):
						w.Header().Set("Content-Type", "image/svg+xml")
					case strings.HasSuffix(r.URL.Path, ".webp"):
						w.Header().Set("Content-Type", "image/webp")
					}
				}

				setWebMIME := func() {
					switch {
					case strings.HasSuffix(strings.ToLower(r.URL.Path), ".html"), strings.HasSuffix(strings.ToLower(r.URL.Path), ".htm"):
						w.Header().Set("Content-Type", "text/html; charset=utf-8")
					case strings.HasSuffix(strings.ToLower(r.URL.Path), ".css"):
						w.Header().Set("Content-Type", "text/css; charset=utf-8")
					default:
						w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
					}
				}

				// 通用：从 dataRoot 服务任意文件（图片 / PDF / HTML）
				if (isImage || isPDF || isWebAsset) && r.URL.Path != "/" {
					rel := strings.TrimPrefix(r.URL.Path, "/")
					rel = filepath.FromSlash(rel)
					clean := filepath.Clean(rel)
					if !strings.HasPrefix(clean, "..") && !filepath.IsAbs(clean) {
						full := filepath.Join(dataRoot, clean)
						absRoot, _ := filepath.Abs(dataRoot)
						absFull, _ := filepath.Abs(full)
						if strings.HasPrefix(absFull, absRoot+string(filepath.Separator)) {
							if _, err := os.Stat(absFull); err == nil {
								if isPDF {
									w.Header().Set("Content-Type", "application/pdf")
								} else if isWebAsset {
									setWebMIME()
								} else {
									setImageMIME()
								}
								http.ServeFile(w, r, absFull)
								return
							}
						}
					}
				}

				application.AssetFileServerFS(assets).ServeHTTP(w, r)
			}),
		},
		Windows: application.WindowsOptions{
			AdditionalBrowserArgs: cfg.AdditionalBrowserArgs,
		},
	})

	// 2. 将 app 注入到 DiaryService 中
	diaryService := NewDiaryService(dataRoot, exeDir, app)
	diaryService.startupMode = startupMode
	if startupMode == "last" {
		diaryService.lastPath = findLastModified(dataRoot, cfg.DirFilter, cfg.FileFilter)
	}
	diaryService.SetFilters(cfg.DirFilter, cfg.FileFilter)

	// 3. 将服务注册到 app 中
	app.RegisterService(application.NewService(diaryService))
	app.RegisterService(application.NewService(wm))

	if cfg.SingleWindow {
		if startupMode == "new" {
			diaryService.pendingAction = "new"
		} else if startupMode == "last" && diaryService.lastPath != "" {
			diaryService.pendingAction = "last"
			diaryService.pendingPath = diaryService.lastPath
		}
	}

	// 4. 创建主窗口
	mainWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:       T("window.main_title"),
		Width:       1000,
		Height:      700,
		MinWidth:    300,
		MinHeight:   200,
		AlwaysOnTop: cfg.AlwaysOnTop,
	})
	wm.SetMainWindow(mainWindow, app)

	// 启动参数分发
	switch startupMode {
	case "new":
		if cfg.SingleWindow {
			mainWindow.Show()
		} else {
			mainWindow.Hide()
			wm.OpenDiaryWindow("__new__")
		}
	case "last":
		lastPath := findLastModified(dataRoot, cfg.DirFilter, cfg.FileFilter)
		if lastPath != "" {
			if cfg.SingleWindow {
				mainWindow.Show()
			} else {
				mainWindow.Hide()
				wm.OpenDiaryWindow(lastPath)
			}
		}
	}

	// 5. 配置系统托盘
	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTooltip(T("tray.tooltip"))

	tray.OnDoubleClick(func() {
		mainWindow.Show()
		mainWindow.Restore()
		mainWindow.Focus()
	})

	trayMenu := app.NewMenu()
	trayMenu.Add(T("tray.open_main")).OnClick(func(ctx *application.Context) {
		mainWindow.Show()
		mainWindow.Restore()
		mainWindow.Focus()
	})
	trayMenu.Add(T("tray.quit")).OnClick(func(ctx *application.Context) {
		app.Quit()
	})
	tray.SetMenu(trayMenu)

	// 最小化自动隐藏（true: 隐藏到托盘，任务栏不可见 / false: 正常最小化）
	if cfg.MinimizeToTray {
		mainWindow.OnWindowEvent(events.Common.WindowMinimise, func(e *application.WindowEvent) {
			mainWindow.Hide()
		})
	}

	// 6. 注册全局快捷键
	if cfg.HotkeyNewMemo != "" {
		hotkey := strings.ReplaceAll(cfg.HotkeyNewMemo, "Win", "Super")
		err := app.GlobalShortcut.Register(hotkey, func() {
			if cfg.SingleWindow {
				diaryService.pendingAction = "new"
				diaryService.pendingPath = ""
				mainWindow.Show()
				mainWindow.Restore()
				mainWindow.Focus()
				time.AfterFunc(100*time.Millisecond, func() {
					mainWindow.EmitEvent("check-pending-action", nil)
				})
			} else {
				wm.OpenDiaryWindow("__new__")
			}
		})
		if err != nil {
			log.Printf("%s", Tf("log.hotkey_register_fail", cfg.HotkeyNewMemo, err))
		} else {
			log.Printf("%s", Tf("log.hotkey_register_ok", cfg.HotkeyNewMemo))
		}
	}

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func findLastModified(root string, dirFilter, fileFilter []string) string {
	var latest string
	var latestTime time.Time
	filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := entry.Name()
		rel, _ := filepath.Rel(root, path)

		if entry.IsDir() {
			if name == assetsDirName {
				return filepath.SkipDir
			}
			for _, pattern := range dirFilter {
				if matchPattern(pattern, name) {
					return filepath.SkipDir // 跳过被过滤的目录
				}
			}
			return nil
		}

		if !strings.HasSuffix(strings.ToLower(name), ".md") {
			return nil
		}

		// 文件过滤
		for _, pattern := range fileFilter {
			if matchPattern(pattern, name) {
				return nil
			}
		}

		info, _ := entry.Info()
		if info != nil && info.ModTime().After(latestTime) {
			latestTime = info.ModTime()
			latest = rel
		}
		return nil
	})
	return latest
}

func defaultGuideContent() string {
	now := time.Now().Format("2006-01-02 15:04")
	// 指南正文走 i18n，翻译串中含 10 个 %s（5 个块各自的创建/修改时间）
	return Tf("guide.content", now, now, now, now, now, now, now, now, now, now)
}
