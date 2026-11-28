package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// 内置默认语言文件（编译进二进制，保证在没有 lang/ 目录时也能运行）。
//
//go:embed lang/*.json
var embeddedLangFS embed.FS

const (
	defaultLocale = "zh-CN" // 默认语言：英文（改为 "zh-CN" 即默认简体中文；config.go 的 defaultConfig 会引用此常量，保持一致）
	langDirName   = "lang"  // 语言文件目录名（位于可执行文件同级）
)

var (
	i18nLocale = defaultLocale
	i18nMsgs   = map[string]string{}
)

// InitI18n 加载指定 locale 的翻译。
// 优先读取 可执行文件同级/lang/<locale>.json（用户可扩展/覆盖），
// 再叠加二进制内嵌的 lang/<locale>.json 作为兜底。
// 若目标语言完全缺失，则回退到 defaultLocale。
func InitI18n(exeDir, locale string) {
	if locale == "" {
		locale = defaultLocale
	}
	msgs := loadMessages(exeDir, locale)
	if len(msgs) == 0 {
		locale = defaultLocale
		msgs = loadMessages(exeDir, locale)
	}
	i18nLocale = locale
	i18nMsgs = msgs
}

// loadMessages 合并「内嵌默认」与「外部用户文件」，外部可覆盖/补充任意 key。
func loadMessages(exeDir, locale string) map[string]string {
	msgs := map[string]string{}

	// 1. 内嵌兜底
	if data, err := embeddedLangFS.ReadFile(langDirName + "/" + locale + ".json"); err == nil {
		var embedded map[string]string
		if json.Unmarshal(data, &embedded) == nil {
			for k, v := range embedded {
				msgs[k] = v
			}
		}
	}

	// 2. 外部用户文件（可新增语言，也可覆盖已有 key）
	extPath := filepath.Join(exeDir, langDirName, locale+".json")
	if data, err := os.ReadFile(extPath); err == nil {
		var ext map[string]string
		if json.Unmarshal(data, &ext) == nil {
			for k, v := range ext {
				msgs[k] = v
			}
		}
	}

	return msgs
}

// T 取翻译；缺失时返回 key 本身，避免界面空白。
func T(key string) string {
	if v, ok := i18nMsgs[key]; ok {
		return v
	}
	return key
}

// Tf 取翻译并按 fmt.Sprintf 规则填充参数（翻译串中使用 %s / %d / %v 等占位符）。
func Tf(key string, args ...any) string {
	tmpl := T(key)
	if len(args) == 0 {
		return tmpl
	}
	return fmt.Sprintf(tmpl, args...)
}

// Errorf 用翻译消息构造 error。统一走常量格式串 "%s"，避免 go vet 报
// "non-constant format string"，同时不依赖 %w（如需包裹原始错误请在调用处用 fmt.Errorf）。
func Errorf(key string, args ...any) error {
	return fmt.Errorf("%s", Tf(key, args...))
}

// I18nLocale 返回当前生效的语言代码（供前端读取）。
func I18nLocale() string { return i18nLocale }

// I18nMessages 返回当前翻译表（供前端读取）。
func I18nMessages() map[string]string { return i18nMsgs }

// EnsureLangFiles 首次运行时，把内嵌的默认语言文件写出到 可执行文件/lang/ 下，
// 方便用户查看与扩展。已存在的文件不会被覆盖（保留用户修改）。
func EnsureLangFiles(exeDir string) {
	dir := filepath.Join(exeDir, langDirName)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return
	}
	entries, err := embeddedLangFS.ReadDir(langDirName)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		outPath := filepath.Join(dir, name)
		if _, statErr := os.Stat(outPath); statErr == nil {
			continue // 已存在，不覆盖
		}
		data, err := embeddedLangFS.ReadFile(langDirName + "/" + name)
		if err != nil {
			continue
		}
		_ = os.WriteFile(outPath, data, 0644)
	}
}
