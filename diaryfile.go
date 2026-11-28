package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Block struct {
	ID           string `json:"id"`
	CreatedTime  string `json:"created_time"`
	ModifiedTime string `json:"modified_time"`
	Content      string `json:"content"`
	Editing      bool   `json:"editing,omitempty"`
}

type Diary struct {
	ID      string  `json:"id"`
	Title   string  `json:"title"`
	Path    string  `json:"path"`
	BgColor string  `json:"bgColor,omitempty"` // 新增：背景色
	Blocks  []Block `json:"blocks"`
}

// 匹配顶部的便笺元数据 (YAML 格式)
var diaryMetaRe = regexp.MustCompile(`(?s)^---\r?\n(.*?)\r?\n---\r?\n`)

// 匹配内容中的块元数据
var blockHeaderRe = regexp.MustCompile(`(?s)---block---\r?\n(.*?)\r?\n---block---\r?\n`)

func parseMetaData(header string) map[string]string {
	meta := make(map[string]string)
	for _, line := range strings.Split(header, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if idx := strings.Index(line, ":"); idx > 0 {
			key := strings.TrimSpace(line[:idx])
			val := strings.TrimSpace(line[idx+1:])
			meta[key] = val
		}
	}
	return meta
}

func ParseDiaryFile(fullPath, relPath string) (Diary, error) {
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return Diary{}, err
	}
	raw := strings.ReplaceAll(string(data), "\r\n", "\n")
	title := strings.TrimSuffix(filepath.Base(relPath), filepath.Ext(relPath))
	d := Diary{ID: relPath, Title: title, Path: relPath}

	// 如果是 ipynb 文件，直接作为单个 Block 存放（只读）
	if strings.HasSuffix(strings.ToLower(relPath), ".ipynb") {
		d.Blocks = []Block{{
			ID:           newUID(),
			CreatedTime:  time.Now().Format("2006-01-02 15:04"),
			ModifiedTime: time.Now().Format("2006-01-02 15:04"),
			Content:      raw, // 直接存整个 JSON 供前端解析
		}}
		return d, nil
	}

	// 如果是 pdf 文件，作为单个占位 Block（只读预览）
	if strings.HasSuffix(strings.ToLower(relPath), ".pdf") {
		info, _ := os.Stat(fullPath)
		t := time.Now().Format("2006-01-02 15:04")
		if info != nil {
			t = info.ModTime().Format("2006-01-02 15:04")
		}
		d.Blocks = []Block{{
			ID:           newUID(),
			CreatedTime:  t,
			ModifiedTime: t,
			Content:      "", // 前端根据 Path 直接加载 PDF，不存内容
		}}
		return d, nil
	}

	// 如果是 html 文件，作为单个占位 Block（只读预览）
	if strings.HasSuffix(strings.ToLower(relPath), ".html") || strings.HasSuffix(strings.ToLower(relPath), ".htm") {
		info, _ := os.Stat(fullPath)
		t := time.Now().Format("2006-01-02 15:04")
		if info != nil {
			t = info.ModTime().Format("2006-01-02 15:04")
		}
		d.Blocks = []Block{{
			ID:           newUID(),
			CreatedTime:  t,
			ModifiedTime: t,
			Content:      "", // 前端根据 Path 直接在 iframe 中加载 HTML，不存内容
		}}
		return d, nil
	}

	// 1. 先检查并剥离文件头部的元数据
	body := raw
	matches := diaryMetaRe.FindStringSubmatch(raw)
	if len(matches) > 1 {
		// 确认确实是元数据而不是第一个块（如果包含 block 关键字说明只是碰巧格式类似，但一般不会）
		if !strings.Contains(matches[1], "---block---") {
			meta := parseMetaData(matches[1])
			d.BgColor = meta["background-color"]
			body = raw[len(matches[0]):] // 剥离头部
		}
	}

	// 2. 解析块内容
	if !strings.Contains(body, "---block---") {
		info, _ := os.Stat(fullPath)
		t := time.Now().Format("2006-01-02 15:04")
		if info != nil {
			t = info.ModTime().Format("2006-01-02 15:04")
		}
		d.Blocks = []Block{{
			ID:           newUID(),
			CreatedTime:  t,
			ModifiedTime: t,
			Content:      strings.TrimRight(body, "\n"),
		}}
		return d, nil
	}

	parts := blockHeaderRe.Split(body, -1)
	headers := blockHeaderRe.FindAllStringSubmatch(body, -1)
	for i, h := range headers {
		meta := parseMetaData(h[1])
		content := ""
		if i+1 < len(parts) {
			content = strings.TrimRight(parts[i+1], "\n")
		}
		d.Blocks = append(d.Blocks, Block{
			ID:           meta["id"],
			CreatedTime:  meta["created_time"],
			ModifiedTime: meta["modified_time"],
			Content:      content,
		})
	}

	if len(d.Blocks) == 0 {
		d.Blocks = []Block{{ID: newUID(), CreatedTime: time.Now().Format("2006-01-02 15:04"), Content: body}}
	}

	return d, nil
}

func SerializeDiary(d Diary) string {
	var sb strings.Builder

	// 1. 写入文件头元数据
	sb.WriteString("---\n")
	sb.WriteString(fmt.Sprintf("background-color: %s\n", d.BgColor))
	sb.WriteString("---\n\n")

	// 2. 写入各个块
	for i, b := range d.Blocks {
		if i > 0 {
			sb.WriteString("\n")
		}
		sb.WriteString("---block---\n")
		sb.WriteString(fmt.Sprintf("id: %s\n", b.ID))
		sb.WriteString(fmt.Sprintf("created_time: %s\n", b.CreatedTime))
		sb.WriteString(fmt.Sprintf("modified_time: %s\n", b.ModifiedTime))
		sb.WriteString("---block---\n")
		sb.WriteString(b.Content)
		sb.WriteString("\n")
	}
	return sb.String()
}

func newUID() string {
	return fmt.Sprintf("%x", time.Now().UnixNano())
}
