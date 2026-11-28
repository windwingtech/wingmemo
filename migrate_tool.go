//go:build ignore

package main

// 这是一个一次性迁移工具。
// 用法：
// go run -tags ignore migrate_tool.go [json路径] [data目录路径]

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// 定义旧版的数据结构
type OldBlock struct {
	ID      string `json:"id"`
	Time    string `json:"time"`
	Content string `json:"content"`
}

type OldDiary struct {
	ID      string     `json:"id"`
	Title   string     `json:"title"`
	BgColor string     `json:"bgColor"`
	Blocks  []OldBlock `json:"blocks"`
}

func main() {
	// 1. 解析命令行参数
	jsonPath := "diaries.json"
	dataRoot := "data"

	args := os.Args[1:]
	if len(args) > 0 {
		jsonPath = args[0]
	}
	if len(args) > 1 {
		dataRoot = args[1]
	}

	fmt.Printf("🚀 开始迁移...\n源 JSON: %s\n目标目录: %s\n\n", jsonPath, dataRoot)

	// 2. 读取旧数据
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		fmt.Printf("❌ 找不到旧数据文件 %s: %v\n", jsonPath, err)
		return
	}

	var oldDiaries []OldDiary
	if err := json.Unmarshal(data, &oldDiaries); err != nil {
		fmt.Printf("❌ 解析 JSON 失败: %v\n", err)
		return
	}

	// 3. 准备新版 data 目录
	if err := os.MkdirAll(dataRoot, 0755); err != nil {
		fmt.Printf("❌ 创建目标目录失败: %v\n", err)
		return
	}

	successCount := 0

	// 4. 遍历转换
	for _, oldD := range oldDiaries {
		// 处理标题作为文件名（过滤非法字符）
		title := oldD.Title
		if title == "" {
			title = "未命名便笺"
		}

		safeTitle := ""
		for _, r := range title {
			if r == '\\' || r == '/' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' {
				continue
			}
			safeTitle += string(r)
		}
		if safeTitle == "" {
			safeTitle = "未命名便笺"
		}

		// 构造新格式的 Markdown 内容
		var sb strings.Builder
		// 头部元数据 (背景色)
		sb.WriteString("---\n")
		sb.WriteString(fmt.Sprintf("background-color: %s\n", oldD.BgColor))
		sb.WriteString("---\n\n")

		// 遍历块并写入
		for i, oldB := range oldD.Blocks {
			if i > 0 {
				sb.WriteString("\n")
			}
			sb.WriteString("---block---\n")
			sb.WriteString(fmt.Sprintf("id: %s\n", oldB.ID))
			sb.WriteString(fmt.Sprintf("created_time: %s\n", oldB.Time))
			sb.WriteString(fmt.Sprintf("modified_time: %s\n", oldB.Time)) // 旧版没有修改时间，用创建时间兜底
			sb.WriteString("---block---\n")
			sb.WriteString(oldB.Content)
			sb.WriteString("\n")
		}

		mdContent := sb.String()
		fileName := safeTitle + ".md"
		fullPath := filepath.Join(dataRoot, fileName)

		// 防止文件重名覆盖
		for i := 1; ; i++ {
			if _, err := os.Stat(fullPath); os.IsNotExist(err) {
				break
			}
			fileName = fmt.Sprintf("%s_%d.md", safeTitle, i)
			fullPath = filepath.Join(dataRoot, fileName)
		}

		err = os.WriteFile(fullPath, []byte(mdContent), 0644)
		if err != nil {
			fmt.Printf("❌ 写入失败 %s: %v\n", fullPath, err)
		} else {
			fmt.Printf("✅ 成功导出: %s (%d 个块)\n", fileName, len(oldD.Blocks))
			successCount++
		}
	}

	fmt.Printf("\n🎉 迁移完成！共成功生成 %d 个 Markdown 文件。\n", successCount)
}
