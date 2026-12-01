package audit

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanFindsPassword(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "recon"), "demo.md", "## 笔记\n\n连接数据库：password=Sup3rS3cret\n")
	found, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) == 0 {
		t.Fatal("应当扫出 password=xxx")
	}
	if found[0].Kind != "明文密码" {
		t.Fatalf("类型不对: %s", found[0].Kind)
	}
	if found[0].Line != 3 {
		t.Fatalf("行号不对: %d", found[0].Line)
	}
}

func TestScanRespectsAllowMarker(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.md", "password=Sup3rS3cret <!-- hint:allow -->\n")
	found, _ := Scan(dir)
	if len(found) != 0 {
		t.Fatalf("带 hint:allow 的行应当被跳过，实际命中 %d 条", len(found))
	}
}

func TestScanSeesTypicalPatterns(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "b.md", ""+
		"-----BEGIN RSA PRIVATE KEY-----\n"+
		"api_key = abcd1234efgh5678\n"+
		"ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABgQC7xyz\n")
	found, _ := Scan(dir)
	if len(found) != 3 {
		t.Fatalf("期望 3 条命中，实际 %d: %+v", len(found), found)
	}
}

func TestScanCleanDir(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "c.md", "## 笔记\n\n这里只有普通说明，没有任何凭据。\n")
	found, _ := Scan(dir)
	if len(found) != 0 {
		t.Fatalf("干净目录不该有命中: %+v", found)
	}
}
