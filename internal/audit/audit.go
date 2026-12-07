// Package audit 扫描数据目录里疑似凭据的内容，配合 git pre-commit hook 使用。
package audit

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Finding 是一条命中。
type Finding struct {
	File   string
	Line   int
	Kind   string
	Text   string
	Ignore bool
}

type rule struct {
	kind string
	re   *regexp.Regexp
}

var rules = []rule{
	{"明文密码", regexp.MustCompile(`(?i)(password|passwd|pwd)\s*[:=]\s*\S{3,}`)},
	{"中文密码", regexp.MustCompile(`(密码|口令|密钥)\s*[:=：]\s*\S{3,}`)},
	{"令牌", regexp.MustCompile(`(?i)\b(token|bearer|jwt|sessionid)\s*[:=]\s*[A-Za-z0-9._\-]{8,}`)},
	{"API Key", regexp.MustCompile(`(?i)\b(api[_-]?key|apikey|secret[_-]?key|access[_-]?key|secret)\s*[:=]\s*[A-Za-z0-9/+=._\-]{8,}`)},
	{"私钥", regexp.MustCompile(`-----BEGIN (RSA |DSA |EC |OPENSSH |PGP )?PRIVATE KEY-----`)},
	{"SSH 公钥/私钥", regexp.MustCompile(`ssh-(rsa|dss|ed25519)\s+AAAA[A-Za-z0-9+/=]{20,}`)},
	{"NTLM 哈希", regexp.MustCompile(`\b[0-9a-fA-F]{32}:[0-9a-fA-F]{32}\b`)},
	{"NTLM 哈希(:1000:)", regexp.MustCompile(`\b[a-fA-F0-9]{32}:[a-fA-F0-9]{32}:[a-fA-F0-9]{32}:[a-fA-F0-9]{32}\b`)},
	{"bcrypt 哈希", regexp.MustCompile(`\$2[abxy]?\$\d{2}\$[./A-Za-z0-9]{53}`)},
	{"连接串凭据", regexp.MustCompile(`(?i)[a-z]+://[^\s:@/]+:[^\s:@/]{3,}@`)},
	{"AWS Key", regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)},
}

const allowMarker = "hint:allow"

// Scan 递归扫描目录下的 md 文件。
func Scan(root string) ([]Finding, error) {
	var out []Finding
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(info.Name()), ".md") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		for _, f := range ScanText(string(b)) {
			f.File = filepath.ToSlash(rel)
			out = append(out, f)
		}
		return nil
	})
	return out, err
}

// ScanText 扫描一段文本（不落盘，Web 编辑保存前用）。
func ScanText(text string) []Finding {
	var out []Finding
	for i, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.Contains(line, allowMarker) {
			continue
		}
		for _, r := range rules {
			m := r.re.FindString(line)
			if m == "" {
				continue
			}
			out = append(out, Finding{Line: i + 1, Kind: r.kind, Text: mask(strings.TrimSpace(m))})
			break
		}
	}
	return out
}

// mask 保留首尾少量字符，避免把凭据原样打到日志/终端里。
func mask(s string) string {
	if len(s) <= 12 {
		return s
	}
	return s[:6] + strings.Repeat("*", 6) + s[len(s)-3:]
}

// PreCommitHook 是需要写入 .git/hooks/pre-commit 的内容。
const PreCommitHook = `#!/bin/sh
# 由 hint hooks install 生成：提交前扫描数据里疑似凭据的内容
BIN=""
for c in hint ./hint ./hint.exe ./dist/hint ./dist/hint.exe ../hint ../hint.exe; do
    if command -v "$c" >/dev/null 2>&1; then BIN="$c"; break; fi
done
if [ -z "$BIN" ]; then
    echo "hint: 未找到可执行文件，跳过凭据自检" >&2
    exit 0
fi
"$BIN" check --quiet || {
    echo "" >&2
    echo "提交被拦下：上面的文件里疑似有凭据。" >&2
    echo "确认要提交的，在该行加注释 hint:allow 后重试；" >&2
    echo "误报可以 git commit --no-verify 跳过。" >&2
    exit 1
}
`
