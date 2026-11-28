package main

import (
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const assetsDirName = "assets"

type DiaryService struct {
	dataRoot      string
	exeDir        string // 专门记录程序根目录
	startupMode   string
	lastPath      string
	dirFilter     []string
	fileFilter    []string
	pendingAction string // 记录挂起的动作，如 "new" 或 "last"
	pendingPath   string // 记录挂起的路径
	app           *application.App
}

// GetStartupInfoAndPending 返回 单窗口模式、启动模式、上次路径、以及当前挂起的任务
func (d *DiaryService) GetStartupInfoAndPending() (bool, string, string, string, string) {
	cfg, _ := LoadOrCreateConfig(d.exeDir)

	// 拉取一次后，清空挂起任务（启动参数和热键共用）
	action := d.pendingAction
	path := d.pendingPath
	d.pendingAction = ""
	d.pendingPath = ""

	return cfg.SingleWindow, d.startupMode, d.lastPath, action, path
}

func (d *DiaryService) SetFilters(dirFilter, fileFilter []string) {
	d.dirFilter = dirFilter
	d.fileFilter = fileFilter
}

// 构造函数增加 exeDir 参数
func NewDiaryService(dataRoot, exeDir string, app *application.App) *DiaryService {
	return &DiaryService{dataRoot: dataRoot, exeDir: exeDir, startupMode: "list", lastPath: "", app: app}
}

func (d *DiaryService) GetDataRoot() string {
	return d.dataRoot
}

// resolveSafe 确保路径不逃逸 dataRoot
func (d *DiaryService) resolveSafe(relPath string) (string, error) {
	clean := filepath.Clean(relPath)
	if clean == "." {
		clean = ""
	}
	if strings.HasPrefix(clean, "..") || filepath.IsAbs(clean) {
		return "", Errorf("error.illegal_path", relPath)
	}
	full := filepath.Join(d.dataRoot, clean)
	absRoot, _ := filepath.Abs(d.dataRoot)
	absFull, _ := filepath.Abs(full)
	if absFull != absRoot && !strings.HasPrefix(absFull, absRoot+string(filepath.Separator)) {
		return "", Errorf("error.path_outside", relPath)
	}
	return full, nil
}

// matchPattern 简单的通配符匹配（* 和 ?）
func matchPattern(pattern, name string) bool {
	// 先转义正则特殊字符
	pattern = regexp.QuoteMeta(pattern)
	// 还原通配符
	pattern = strings.ReplaceAll(pattern, `\*`, `.*`)
	pattern = strings.ReplaceAll(pattern, `\?`, `.`)
	re, err := regexp.Compile("^(?i)" + pattern + "$")
	if err != nil {
		return false
	}
	return re.MatchString(name)
}

// ListDir 列出指定目录下的子目录和 .md 文件
func (d *DiaryService) ListDir(relDir string) (dirs []string, diaries []Diary, err error) {
	full, err := d.resolveSafe(relDir)
	if err != nil {
		return nil, nil, err
	}
	entries, err := os.ReadDir(full)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			if name == assetsDirName {
				continue
			}
			// 👇 应用目录过滤
			skipDir := false
			for _, pattern := range d.dirFilter {
				if matchPattern(pattern, name) {
					skipDir = true
					break
				}
			}
			if skipDir {
				continue
			}

			// 将反斜杠替换为正斜杠，统一路径格式
			relPath := filepath.ToSlash(filepath.Join(relDir, name))
			dirs = append(dirs, relPath)
		} else if strings.HasSuffix(strings.ToLower(name), ".md") || strings.HasSuffix(strings.ToLower(name), ".ipynb") || strings.HasSuffix(strings.ToLower(name), ".pdf") || strings.HasSuffix(strings.ToLower(name), ".html") || strings.HasSuffix(strings.ToLower(name), ".htm") {
			// 👇 应用文件过滤
			skipFile := false
			for _, pattern := range d.fileFilter {
				if matchPattern(pattern, name) {
					skipFile = true
					break
				}
			}
			if skipFile {
				continue
			}

			childRel := filepath.Join(relDir, name)
			diary, err := ParseDiaryFile(filepath.Join(full, name), childRel)
			if err != nil {
				// fmt.Printf("[Go 错误] 解析便笺失败 %s: %v\n", childRel, err)
			} else {
				// fmt.Printf("[Go 成功] 读取便笺: %s, 包含 %d 个块\n", childRel, len(diary.Blocks))
				diaries = append(diaries, diary) // 如果 ParseDiaryFile 报错，会被静默跳过
			}
		}
	}
	return dirs, diaries, nil
}

// CreateDir 在指定目录下新建子目录（分组）
func (d *DiaryService) CreateDir(relDir, dirName string) error {
	if dirName == "" {
		return Errorf("error.dir_name_empty")
	}
	relPath := filepath.Join(relDir, dirName)
	fullPath, err := d.resolveSafe(relPath)
	if err != nil {
		return err
	}
	return os.MkdirAll(fullPath, 0755)
}

// RenameDiary 重命名便笺/附件文件（保留原文件后缀）
func (d *DiaryService) RenameDiary(oldRelPath, newTitle string) (string, error) {
	dir := filepath.Dir(oldRelPath)
	ext := strings.ToLower(filepath.Ext(oldRelPath))
	if ext == "" {
		ext = ".md"
	}
	// 清理文件名中不允许的字符
	newTitle = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`\/:*?"<>|`, r) {
			return -1
		}
		return r
	}, strings.TrimSpace(newTitle))

	if newTitle == "" {
		newTitle = T("default.diary_title")
	}

	newRelPath := filepath.Join(dir, newTitle+ext)
	if oldRelPath == newRelPath {
		return oldRelPath, nil // 名字没变
	}

	oldFull, err := d.resolveSafe(oldRelPath)
	if err != nil {
		return "", err
	}
	newFull, err := d.resolveSafe(newRelPath)
	if err != nil {
		return "", err
	}

	// 如果新文件名已存在，为了安全，不覆盖，加个后缀
	for i := 1; ; i++ {
		if _, err := os.Stat(newFull); os.IsNotExist(err) {
			break
		}
		newRelPath = filepath.Join(dir, fmt.Sprintf("%s_%d%s", newTitle, i, ext))
		newFull, _ = d.resolveSafe(newRelPath)
	}

	if err := os.Rename(oldFull, newFull); err != nil {
		return "", err
	}
	return newRelPath, nil
}

func (d *DiaryService) ReadDiary(relPath string) (Diary, error) {
	full, err := d.resolveSafe(relPath)
	if err != nil {
		return Diary{}, err
	}
	return ParseDiaryFile(full, relPath)
}

func (d *DiaryService) SaveDiary(diary Diary) error {
	ext := strings.ToLower(filepath.Ext(diary.Path))
	// 非 .md 文件（ipynb / pdf 等）只读预览，不参与序列化保存
	if ext != ".md" {
		return nil
	}
	full, err := d.resolveSafe(diary.Path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		return err
	}
	now := time.Now().Format("2006-01-02 15:04")
	for i := range diary.Blocks {
		if diary.Blocks[i].ID == "" {
			diary.Blocks[i].ID = newUID()
		}
		if diary.Blocks[i].CreatedTime == "" {
			diary.Blocks[i].CreatedTime = now
		}
		diary.Blocks[i].ModifiedTime = now
	}
	return os.WriteFile(full, []byte(SerializeDiary(diary)), 0644)
}

func (d *DiaryService) CreateDiary(relDir, title string) (Diary, error) {
	if title == "" {
		title = T("default.diary_title")
	}
	relPath := filepath.Join(relDir, title+".md")
	full, err := d.resolveSafe(relPath)
	if err != nil {
		return Diary{}, err
	}
	for i := 1; ; i++ {
		if _, statErr := os.Stat(full); os.IsNotExist(statErr) {
			break
		}
		relPath = filepath.Join(relDir, fmt.Sprintf("%s_%d.md", title, i))
		full, _ = d.resolveSafe(relPath)
	}
	now := time.Now().Format("2006-01-02 15:04")
	diary := Diary{
		ID:    relPath,
		Title: title,
		Path:  relPath,
		Blocks: []Block{{
			ID:           newUID(),
			CreatedTime:  now,
			ModifiedTime: now,
			Content:      "",
			Editing:      true,
		}},
	}
	if err := d.SaveDiary(diary); err != nil {
		return Diary{}, err
	}
	return diary, nil
}

func (d *DiaryService) DeleteDiary(relPath string) error {
	full, err := d.resolveSafe(relPath)
	if err != nil {
		return err
	}

	ext := strings.ToLower(filepath.Ext(relPath))
	// ipynb / pdf 等只读文件不需要提取图片引用，直接删
	if ext != ".md" {
		return os.Remove(full)
	}

	// 1. 先读出文件内容，用来提取图片引用
	data, _ := os.ReadFile(full)
	relDir := filepath.Dir(relPath)
	if relDir == "." {
		relDir = ""
	}

	// 2. 精准删除这篇便笺关联的图片
	d.cleanupImagesFromContent(string(data), relDir)

	// 3. 删除 .md 文件
	return os.Remove(full)
}

func (d *DiaryService) Search(keyword string) (dirs []string, diaries []Diary, err error) {
	keyword = strings.ToLower(keyword)
	err = filepath.WalkDir(d.dataRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		rel, _ := filepath.Rel(d.dataRoot, path)
		if rel == "." {
			return nil
		}
		if entry.IsDir() {
			if entry.Name() == assetsDirName {
				return filepath.SkipDir
			}
			if strings.Contains(strings.ToLower(entry.Name()), keyword) {
				dirs = append(dirs, rel)
			}
		} else {
			nameLower := strings.ToLower(entry.Name())
			if strings.HasSuffix(nameLower, ".md") || strings.HasSuffix(nameLower, ".ipynb") || strings.HasSuffix(nameLower, ".pdf") || strings.HasSuffix(nameLower, ".html") || strings.HasSuffix(nameLower, ".htm") {
				if strings.Contains(strings.ToLower(entry.Name()), keyword) {
					diary, err := ParseDiaryFile(path, rel)
					if err == nil {
						diaries = append(diaries, diary)
					}
				}
			}
		}
		return nil
	})
	return dirs, diaries, err
}

// SaveImage 保存图片到便笺所在目录的 assets/ 下。
// relDiaryPath 是便笺相对于 data/ 的路径，用于确定 assets 目录位置。
// 返回的引用路径是相对于便笺所在目录的 "assets/xxx.png|svg|jpg|gif|webp"。
func (d *DiaryService) SaveImage(relDiaryPath, base64Data string) (string, error) {
	var mimeHeader string
	commaIdx := strings.Index(base64Data, ",")
	if commaIdx != -1 {
		mimeHeader = base64Data[:commaIdx]
		base64Data = base64Data[commaIdx+1:]
	}

	imgBytes, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return "", fmt.Errorf("%s: %w", T("error.image_decode"), err)
	}

	// 根据 dataURL 的 mime 选择文件后缀
	ext := ".png"
	switch mimeHeader {
	case "data:image/svg+xml;base64":
		ext = ".svg"
	case "data:image/jpeg;base64":
		ext = ".jpg"
	case "data:image/gif;base64":
		ext = ".gif"
	case "data:image/webp;base64":
		ext = ".webp"
	case "data:image/bmp;base64":
		ext = ".bmp"
	case "data:image/png;base64":
		ext = ".png"
	}

	// 确定便笺所在目录
	diaryDirRel := filepath.Dir(relDiaryPath)
	if diaryDirRel == "." {
		diaryDirRel = ""
	}
	assetsRel := filepath.Join(diaryDirRel, assetsDirName)
	assetsFull, err := d.resolveSafe(assetsRel)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(assetsFull, 0755); err != nil {
		return "", err
	}

	fileName := fmt.Sprintf("img_%d%s", time.Now().UnixNano(), ext)
	imgPath := filepath.Join(assetsFull, fileName)
	if err := os.WriteFile(imgPath, imgBytes, 0644); err != nil {
		return "", err
	}

	return assetsDirName + "/" + fileName, nil
}

// cleanupUnusedImages 扫描 data 下所有 .md，清理未被引用的 assets 图片。
// 注意：图片引用是相对便笺所在目录的 assets/xxx，因此按文件所在目录分别统计。
func (d *DiaryService) cleanupUnusedImages() {
	imgRe := regexp.MustCompile(`assets/([a-zA-Z0-9_\-\.]+)`)

	// 收集每个目录下被引用的图片
	usedByDir := make(map[string]map[string]bool) // dir -> filename -> true

	filepath.WalkDir(d.dataRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
			return nil
		}
		dir := filepath.Dir(path)
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		matches := imgRe.FindAllStringSubmatch(string(data), -1)
		if len(matches) == 0 {
			return nil
		}
		if usedByDir[dir] == nil {
			usedByDir[dir] = make(map[string]bool)
		}
		for _, m := range matches {
			if len(m) > 1 {
				usedByDir[dir][m[1]] = true
			}
		}
		return nil
	})

	// 遍历所有 assets 目录，删除未引用图片
	filepath.WalkDir(d.dataRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || !entry.IsDir() || entry.Name() != assetsDirName {
			return nil
		}
		parentDir := filepath.Dir(path)
		used := usedByDir[parentDir]
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if used == nil || !used[e.Name()] {
				os.Remove(filepath.Join(path, e.Name()))
				fmt.Printf("%s\n", Tf("log.cleanup_image", parentDir, e.Name()))
			}
		}
		return nil
	})
}

// cleanupImagesFromContent 扫描文本，提取其中的图片引用，并去其所在的 assets 目录下删除
func (d *DiaryService) cleanupImagesFromContent(content, relDir string) {
	if content == "" {
		return
	}
	// 匹配 ![alt](src) 的 src
	imgRe := regexp.MustCompile(`!\[[^\]]*\]\(([^)\s"']+)\)`)
	matches := imgRe.FindAllStringSubmatch(content, -1)
	for _, m := range matches {
		src := m[1]
		if strings.HasPrefix(src, "http") || strings.HasPrefix(src, "data:") {
			continue
		}
		// 归一化为相对库路径
		var relLib string
		if strings.HasPrefix(src, "/assets/") {
			relLib = strings.TrimPrefix(src, "/assets/")
		} else if strings.HasPrefix(src, "/") {
			relLib = strings.TrimPrefix(src, "/")
		} else {
			// 相对便笺目录
			relLib = filepath.ToSlash(filepath.Join(relDir, src))
		}
		// 只清理位于 assets/ 下的图片（避免误删用户其他文件）
		if !strings.Contains(relLib, "assets/") {
			continue
		}
		full, err := d.resolveSafe(filepath.FromSlash(relLib))
		if err != nil {
			continue
		}
		os.Remove(full)
	}
}

// CleanupBlockImages 用于前端在删除特定便笺块时，精准清理该块内的图片
func (d *DiaryService) CleanupBlockImages(content string, diaryRelPath string) error {
	relDir := filepath.Dir(diaryRelPath)
	if relDir == "." {
		relDir = ""
	}
	d.cleanupImagesFromContent(content, relDir)
	return nil
}

// CleanupAllImages 全盘扫描并清理所有未引用的图片，返回删除的图片数量
func (d *DiaryService) CleanupAllImages() (int, error) {
	count := 0
	imgRe := regexp.MustCompile(`assets/([a-zA-Z0-9_\-\.]+)`)

	// 收集被引用的图片
	usedByDir := make(map[string]map[string]bool)
	filepath.WalkDir(d.dataRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
			return nil
		}
		dir := filepath.Dir(path)
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		matches := imgRe.FindAllStringSubmatch(string(data), -1)
		if len(matches) > 0 {
			if usedByDir[dir] == nil {
				usedByDir[dir] = make(map[string]bool)
			}
			for _, m := range matches {
				if len(m) > 1 {
					usedByDir[dir][m[1]] = true
				}
			}
		}
		return nil
	})

	// 遍历所有 assets 目录清理
	filepath.WalkDir(d.dataRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || !entry.IsDir() || entry.Name() != assetsDirName {
			return nil
		}
		parentDir := filepath.Dir(path)
		used := usedByDir[parentDir]
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if used == nil || !used[e.Name()] {
				if err := os.Remove(filepath.Join(path, e.Name())); err == nil {
					count++
					fmt.Printf("%s\n", Tf("log.cleanup_image2", parentDir, e.Name()))
				}
			}
		}
		return nil
	})
	return count, nil
}

func (d *DiaryService) ExportMarkdown(diary Diary) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# %s\n\n", diary.Title))
	for _, b := range diary.Blocks {
		sb.WriteString(fmt.Sprintf("## %s\n\n%s\n\n", b.CreatedTime, b.Content))
	}
	return sb.String()
}

func (d *DiaryService) OpenSettingFile() error {
	cfgPath := filepath.Join(d.exeDir, ".env")
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		LoadOrCreateConfig(d.exeDir)
	}
	return exec.Command("notepad.exe", cfgPath).Start()
}

// DeleteDir 删除目录及其所有内容
func (d *DiaryService) DeleteDir(relDir string) error {
	full, err := d.resolveSafe(relDir)
	if err != nil {
		return err
	}
	// 安全检查：不允许删除 data 根目录
	if full == d.dataRoot {
		return Errorf("error.cannot_delete_root")
	}
	return os.RemoveAll(full)
}

// MoveDiary 移动便笺到目标目录，并处理图片的移动
func (d *DiaryService) MoveDiary(oldRelPath, targetRelDir string) (string, error) {
	fileName := filepath.Base(oldRelPath)
	ext := strings.ToLower(filepath.Ext(oldRelPath))
	newRelPath := filepath.Join(targetRelDir, fileName)

	oldFull, err := d.resolveSafe(oldRelPath)
	if err != nil {
		return "", err
	}
	newFull, err := d.resolveSafe(newRelPath)
	if err != nil {
		return "", err
	}

	// 防止移动到同名文件覆盖
	for i := 1; ; i++ {
		if _, err := os.Stat(newFull); os.IsNotExist(err) {
			break
		}
		base := strings.TrimSuffix(fileName, ext)
		newRelPath = filepath.Join(targetRelDir, fmt.Sprintf("%s_%d%s", base, i, ext))
		newFull, _ = d.resolveSafe(newRelPath)
	}

	// 1. 移动文件
	if err := os.Rename(oldFull, newFull); err != nil {
		return "", err
	}

	// 2. 仅对 .md 处理图片移动逻辑（ipynb / pdf 无内部图片引用）
	if ext != ".md" {
		return newRelPath, nil
	}

	data, _ := os.ReadFile(newFull)
	imgRe := regexp.MustCompile(`assets/([a-zA-Z0-9_\-\.]+)`)
	matches := imgRe.FindAllStringSubmatch(string(data), -1)

	oldDir := filepath.Dir(oldFull)
	newDir := filepath.Dir(newFull)

	if len(matches) > 0 && oldDir != newDir {
		oldAssets := filepath.Join(oldDir, assetsDirName)
		newAssets := filepath.Join(newDir, assetsDirName)
		os.MkdirAll(newAssets, 0755)

		for _, m := range matches {
			if len(m) > 1 {
				imgName := m[1]
				oldImg := filepath.Join(oldAssets, imgName)
				newImg := filepath.Join(newAssets, imgName)

				// 跨目录移动图片
				if _, err := os.Stat(oldImg); err == nil {
					// 如果目标目录已有同名图片，加个随机后缀防冲突
					if _, err := os.Stat(newImg); err == nil {
						ext := filepath.Ext(imgName)
						base := strings.TrimSuffix(imgName, ext)
						imgName = fmt.Sprintf("%s_%s%s", base, newUID()[:6], ext)
						newImg = filepath.Join(newAssets, imgName)

						// 更新文本里的引用
						data = []byte(strings.ReplaceAll(string(data), m[1], imgName))
					}
					os.Rename(oldImg, newImg)
				}
			}
		}
		os.WriteFile(newFull, data, 0644)
	}

	return newRelPath, nil
}

// MoveDir 移动整个目录（包含其中的 assets）
func (d *DiaryService) MoveDir(oldRelDir, targetRelDir string) (string, error) {
	dirName := filepath.Base(oldRelDir)
	newRelDir := filepath.Join(targetRelDir, dirName)

	oldFull, err := d.resolveSafe(oldRelDir)
	if err != nil {
		return "", err
	}
	newFull, err := d.resolveSafe(newRelDir)
	if err != nil {
		return "", err
	}

	// 防止同名
	for i := 1; ; i++ {
		if _, err := os.Stat(newFull); os.IsNotExist(err) {
			break
		}
		newRelDir = filepath.Join(targetRelDir, fmt.Sprintf("%s_%d", dirName, i))
		newFull, _ = d.resolveSafe(newRelDir)
	}

	if err := os.Rename(oldFull, newFull); err != nil {
		return "", err
	}
	return newRelDir, nil
}

// LogFromFrontend 用于前端在生产环境将日志写进后端的 debug.log
func (d *DiaryService) LogFromFrontend(msg string) {
	log.Printf("%s", Tf("log.frontend", msg))
}

// GetI18n 返回当前语言代码与完整翻译表，供前端启动时加载以渲染本地化界面。
func (d *DiaryService) GetI18n() (string, map[string]string) {
	return I18nLocale(), I18nMessages()
}

// OpenExternalFile 调用系统默认关联程序或 VS Code 打开文件
func (d *DiaryService) OpenExternalFile(relPath string) error {
	fullPath, err := d.resolveSafe(relPath)
	if err != nil {
		return err
	}

	// 在 Windows 上，直接调用 "code" 命令（需确保 VS Code 已加入环境变量）
	cmd := exec.Command("code", fullPath)
	if err := cmd.Start(); err == nil {
		return nil
	}

	// 如果没装 VS Code 或没配环境变量，则退回使用系统默认的关联程序打开
	return exec.Command("cmd", "/c", "start", "", fullPath).Start()
}

// GetCompactMode 供前端启动时读取
func (d *DiaryService) GetCompactMode() bool {
	cfg, _ := LoadOrCreateConfig(d.exeDir)
	return cfg.CompactMode
}

// SetCompactMode 供前端点击时保存
func (d *DiaryService) SetCompactMode(enable bool) error {
	// 这里需要简单的文本替换或重写 .env
	envPath := filepath.Join(d.exeDir, ".env")
	data, err := os.ReadFile(envPath)
	if err != nil {
		return err
	}

	// 简单的文本替换
	oldStr := fmt.Sprintf("COMPACT_MODE=%v", !enable)
	newStr := fmt.Sprintf("COMPACT_MODE=%v", enable)
	content := strings.Replace(string(data), oldStr, newStr, 1)
	// 兼容可能的大小写问题
	oldStr2 := fmt.Sprintf("COMPACT_MODE=%v", strings.ToUpper(fmt.Sprintf("%v", !enable)))
	newStr2 := fmt.Sprintf("COMPACT_MODE=%v", enable)
	content = strings.Replace(content, oldStr2, newStr2, 1)

	return os.WriteFile(envPath, []byte(content), 0644)
}

// OpenExternalUrl 调用系统默认浏览器打开 URL
func (d *DiaryService) OpenExternalUrl(url string) error {
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		if d.app != nil {
			return d.app.Browser.OpenURL(url)
		}
		// 降级
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	}
	return Errorf("error.illegal_url")
}
