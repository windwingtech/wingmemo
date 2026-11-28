package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type AppConfig struct {
	SingleWindow          bool
	AdditionalBrowserArgs []string
	DataDir               string   // 数据目录配置
	AlwaysOnTop           bool     // 是否将日志窗口置顶
	MinimizeToTray        bool     // 最小化时自动隐藏（任务栏不可见）
	DirFilter             []string // 目录过滤规则
	FileFilter            []string // 文件过滤规则
	HotkeyNewMemo         string   // 新增便笺的热键
	CompactMode           bool     // 便笺卡片紧凑模式
	Locale                string   // 界面语言（如 zh-CN / en-US），对应 lang/ 目录下的语言文件
}

func defaultConfig() AppConfig {
	return AppConfig{
		SingleWindow:   false,
		DataDir:        "",            // 默认为空，main.go 会兜底处理为 exeDir/data
		AlwaysOnTop:    false,         // 默认为 false
		MinimizeToTray: false,         // 默认正常最小化
		DirFilter:      []string{},    // 默认为空，表示显示所有
		FileFilter:     []string{},    // 默认为空，表示显示所有
		HotkeyNewMemo:  "Win+Shift+N", // 默认 Win+Shift+N
		CompactMode:    false,         // 默认关闭
		Locale:         defaultLocale, // 默认语言，与 i18n.defaultLocale 保持一致（切换默认语言只改 i18n.go 一处）
		AdditionalBrowserArgs: []string{
			"--disable-gpu",
			"--disable-software-rasterizer",
			"--disable-dev-shm-usage",
			"--disable-background-networking",
			"--disable-component-update",
			"--disable-sync",
		},
	}
}

// LoadOrCreateConfig 读取 .env, 如果不存在则创建
func LoadOrCreateConfig(exeDir string) (AppConfig, error) {
	envPath := filepath.Join(exeDir, ".env")
	cfg := defaultConfig()

	// 1. 尝试读取 .env
	data, err := os.ReadFile(envPath)
	if os.IsNotExist(err) {
		// 创建默认的 .env（内容走 i18n，按当前语言生成注释），
		// 并用刚写入的模板内容继续往下解析，保证模板里的 LOCALE 等默认值立即生效
		// （而不是直接 return 落回 defaultConfig 的值）
		tmpl := T("config.env_template")
		if werr := os.WriteFile(envPath, []byte(tmpl), 0644); werr == nil {
			data = []byte(tmpl)
			err = nil
		}
	}
	if err != nil {
		return cfg, err
	}

	// 2. 解析 .env 文件
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// 跳过空行和纯注释行
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// 找到第一个等号
		idx := strings.Index(line, "=")
		if idx == -1 {
			continue
		}

		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])

		// 处理行尾注释 (例如：SINGLE_WINDOW=true # 这是注释)
		if commentIdx := strings.Index(val, "#"); commentIdx != -1 {
			val = strings.TrimSpace(val[:commentIdx])
		}

		switch key {
		case "SINGLE_WINDOW":
			cfg.SingleWindow = strings.ToLower(val) == "true" || val == "1"
		case "DATA_DIR":
			cfg.DataDir = val
		// 在 switch key 解析中加入：
		case "WINDOW_ALWAYS_ON_TOP":
			cfg.AlwaysOnTop = strings.ToLower(val) == "true" || val == "1"
		case "MINIMIZE_TO_TRAY":
			cfg.MinimizeToTray = strings.ToLower(val) == "true" || val == "1"
		case "DIR_FILTER": // 解析目录过滤
			if val != "" {
				parts := strings.Split(val, ",")
				for _, p := range parts {
					if p = strings.TrimSpace(p); p != "" {
						cfg.DirFilter = append(cfg.DirFilter, p)
					}
				}
			}
		case "FILE_FILTER": // 解析文件过滤
			if val != "" {
				parts := strings.Split(val, ",")
				for _, p := range parts {
					if p = strings.TrimSpace(p); p != "" {
						cfg.FileFilter = append(cfg.FileFilter, p)
					}
				}
			}
		case "HOTKEY_NEW_MEMO":
			if val != "" {
				cfg.HotkeyNewMemo = val
			}
		case "COMPACT_MODE":
			cfg.CompactMode = strings.ToLower(val) == "true" || val == "1"
		case "LOCALE":
			if val != "" {
				cfg.Locale = val
			}
		case "ADDITIONAL_BROWSER_ARGS":
			if val == "" {
				// 👇 如果明确写了等号但值为空，代表用户想清空参数
				cfg.AdditionalBrowserArgs = []string{}
			} else {
				// 支持逗号或空格分隔
				val = strings.ReplaceAll(val, " ", ",")
				parts := strings.Split(val, ",")
				var args []string
				for _, p := range parts {
					if p = strings.TrimSpace(p); p != "" {
						args = append(args, p)
					}
				}
				if len(args) > 0 {
					cfg.AdditionalBrowserArgs = args
				}
			}
		}
	}

	return cfg, nil
}

// helper 用于需要在其他地方解析布尔值的地方
func parseBool(val string) bool {
	b, _ := strconv.ParseBool(val)
	return b
}
