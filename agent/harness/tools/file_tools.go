package tools

import (
	"os"
	"path/filepath"
	"strings"
)

// WorkDir 是全局工作目录，调用方应在 init 或启动时设置，等价于 Python 的 WORKDIR 全局变量。
var WorkDir string

// def run_read(path, limit=None):
//     lines = safe_path(path).read_text().splitlines()
//     if limit:
//         lines = lines[:limit]
//     return "\n".join(lines)

func RunRead(path string, limit int) (string, error) {
	p, err := SafePath(path)
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(data), "\n")
	if limit > 0 && len(lines) > limit {
		lines = lines[:limit]
	}
	return strings.Join(lines, "\n"), nil
}

// RunWrite 将 content 写入文件，返回写入字节数。
func RunWrite(path, content string) (int, error) {
	p, err := SafePath(path)
	if err != nil {
		return 0, err
	}
	n := len([]byte(content))
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		return 0, err
	}
	return n, nil
}

// def run_write(path, content):
//     safe_path(path).write_text(content)
//     return f"Wrote {len(content)} bytes to {path}"

// RunEdit 将文件中首次出现的 oldText 替换为 newText。
// 找不到 oldText 时返回 false（等价 Python 的 "Error: text not found" 提示由调用方决定）。
func RunEdit(path, oldText, newText string) (bool, error) {
	p, err := SafePath(path)
	if err != nil {
		return false, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return false, err
	}
	text := string(data)
	if !strings.Contains(text, oldText) {
		return false, nil
	}
	// 仅替换第一次出现（等价于 replace(..., 1)）
	newText2 := strings.Replace(text, oldText, newText, 1)
	if err := os.WriteFile(p, []byte(newText2), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

// def run_edit(path, old_text, new_text):
//     text = safe_path(path).read_text()
//     if old_text not in text:
//         return "Error: text not found"
//     safe_path(path).write_text(text.replace(old_text, new_text, 1))
//     return f"Edited {path}"

// RunGlob 在 WorkDir 内按 pattern 匹配文件，返回匹配到的相对路径，用换行连接。
func RunGlob(pattern string) (string, error) {
	root := WorkDir
	if root == "" {
		root = "."
	}
	matches, err := filepath.Glob(filepath.Join(root, pattern))
	if err != nil {
		return "", err
	}
	// 转成相对 WorkDir 的路径，保持与 Python root_dir 行为一致
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		rel, rerr := filepath.Rel(root, m)
		if rerr != nil {
			rel = m
		}
		out = append(out, rel)
	}
	return strings.Join(out, "\n"), nil
}

// def run_glob(pattern):
//     import glob as g
//     return "\n".join(g.glob(pattern, root_dir=WORKDIR))

// SafePath 等价于 Python 的 safe_path：把传入路径约束在 WorkDir 之内，防止目录穿越。
// 如果 WorkDir 为空，则退化为仅做路径清洗（Clean）。
func SafePath(path string) (string, error) {
	clean := filepath.Clean(path)
	if WorkDir == "" {
		return clean, nil
	}
	// 拼成绝对路径后再判断是否在 WorkDir 之下
	abs := filepath.Join(WorkDir, clean)
	rel, err := filepath.Rel(WorkDir, abs)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(rel, "..") {
		return "", os.ErrPermission // 试图逃出 WorkDir
	}
	return abs, nil
}
