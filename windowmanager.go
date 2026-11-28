package main

import (
	"net/url"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type WindowManager struct {
	app         *application.App
	mainWindow  *application.WebviewWindow
	openWindows map[string]*application.WebviewWindow
	mu          sync.Mutex
	alwaysOnTop bool
}

func NewWindowManager() *WindowManager {
	return &WindowManager{openWindows: make(map[string]*application.WebviewWindow)}
}

// 设置置顶配置
func (wm *WindowManager) SetAlwaysOnTop(alwaysOnTop bool) {
	wm.alwaysOnTop = alwaysOnTop
}

func (wm *WindowManager) SetMainWindow(w *application.WebviewWindow, app *application.App) {
	wm.mainWindow = w
	wm.app = app
}

// OpenDiaryWindow 打开（或激活）便笺窗口
func (wm *WindowManager) OpenDiaryWindow(relPath string) {
	wm.mu.Lock()
	defer wm.mu.Unlock()
	if w, ok := wm.openWindows[relPath]; ok {
		w.Restore()
		w.Focus()
		return
	}
	w := wm.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:       T("window.diary_title"),
		Width:       900,
		Height:      700,
		MinWidth:    400,
		MinHeight:   300,
		URL:         "/?diary=" + url.QueryEscape(relPath),
		AlwaysOnTop: wm.alwaysOnTop, // 置顶
	})
	wm.openWindows[relPath] = w
	w.Show()
	w.Focus()
	w.OnWindowEvent(events.Common.WindowClosing, func(e *application.WindowEvent) {
		wm.mu.Lock()
		// 按窗口实例清理，兼容改名后缓存键变化的情况
		for k, v := range wm.openWindows {
			if v == w {
				delete(wm.openWindows, k)
			}
		}
		wm.mu.Unlock()
	})
}

// UpdateDiaryWindowPath 在便笺改名后同步窗口缓存键，避免同一文件被重复打开
func (wm *WindowManager) UpdateDiaryWindowPath(oldPath, newPath string) {
	if oldPath == newPath {
		return
	}
	wm.mu.Lock()
	defer wm.mu.Unlock()
	if w, ok := wm.openWindows[oldPath]; ok {
		delete(wm.openWindows, oldPath)
		wm.openWindows[newPath] = w
	}
}

// ShowListWindow 显示并激活便笺列表窗口，并定位到指定目录
func (wm *WindowManager) ShowListWindow(relDir string) {
	if wm.mainWindow == nil {
		return
	}
	wm.mainWindow.Show()
	wm.mainWindow.Restore()
	wm.mainWindow.Focus()
	wm.mainWindow.EmitEvent("navigate-to-dir", relDir)
}

func (wm *WindowManager) HandleSecondInstance(args []string) {
	if wm.mainWindow != nil {
		wm.mainWindow.Restore()
		wm.mainWindow.Focus()
	}
	for _, arg := range args {
		switch arg {
		case "--new":
			wm.mainWindow.EmitEvent("open-new-tab", nil)
		case "--last":
			wm.mainWindow.EmitEvent("open-last-tab", nil)
		}
	}
}
