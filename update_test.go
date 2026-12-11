package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestParseGitHubRepo(t *testing.T) {
	owner, repo, err := parseGitHubRepo("https://github.com/GitHub-hai/HopSock")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if owner != "GitHub-hai" || repo != "HopSock" {
		t.Fatalf("got owner=%q repo=%q", owner, repo)
	}

	owner, repo, err = parseGitHubRepo("https://github.com/GitHub-hai/HopSock.git/")
	if err != nil || owner != "GitHub-hai" || repo != "HopSock" {
		t.Fatalf("unexpected parse result: owner=%q repo=%q err=%v", owner, repo, err)
	}

	if _, _, err := parseGitHubRepo("https://github.com/only-owner"); err == nil {
		t.Fatal("expected error for invalid repo URL")
	}
}

func TestIsNewerVersion(t *testing.T) {
	cases := []struct {
		current string
		latest  string
		want    bool
	}{
		{"v1.0.0", "v1.0.1", true},
		{"1.0.1", "v1.2.0", true},
		{"v1.2.0", "v1.10.0", true},
		{"v1.0.2", "v1.0.2", false},
		{"v1.0.3", "v1.0.2", false},
		{"v1.0.2-beta.1", "v1.0.2", true},
		{"v1.0.2", "v1.0.2-beta.1", false},
		{"dev", "v9.9.9", false},
		{"", "v1.0.0", false},
		{"v1.0.0", "invalid", false},
	}

	for _, tc := range cases {
		if got := isNewerVersion(tc.current, tc.latest); got != tc.want {
			t.Errorf("isNewerVersion(%q, %q) = %v, want %v", tc.current, tc.latest, got, tc.want)
		}
	}
}

func TestCheckUpdateWithMockServer(t *testing.T) {
	origBase := githubAPIBaseURL
	origVer := Version
	t.Cleanup(func() {
		githubAPIBaseURL = origBase
		Version = origVer
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/GitHub-hai/HopSock/releases/latest" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Accept") != "application/vnd.github+json" {
			t.Fatalf("unexpected Accept header: %q", r.Header.Get("Accept"))
		}
		_ = json.NewEncoder(w).Encode(githubRelease{
			TagName: "v1.2.0",
			Body:    "- 新增自动更新\n- 修复若干问题",
			HTMLURL: "https://github.com/GitHub-hai/HopSock/releases/tag/v1.2.0",
			Assets: []githubAsset{
				{Name: "hopsock-windows-amd64.exe", BrowserDownloadURL: "https://github.com/GitHub-hai/HopSock/releases/download/v1.2.0/hopsock-windows-amd64.exe"},
				{Name: "hopsock-linux-amd64.tar.gz", BrowserDownloadURL: "https://github.com/GitHub-hai/HopSock/releases/download/v1.2.0/hopsock-linux-amd64.tar.gz"},
				{Name: "hopsock-macos-universal.zip", BrowserDownloadURL: "https://github.com/GitHub-hai/HopSock/releases/download/v1.2.0/hopsock-macos-universal.zip"},
			},
		})
	}))
	defer srv.Close()

	githubAPIBaseURL = srv.URL
	app := NewApp()

	// 本地 dev 构建应静默跳过检查
	Version = "dev"
	info, err := app.CheckUpdate()
	if err != nil {
		t.Fatalf("CheckUpdate dev failed: %v", err)
	}
	if info.HasUpdate {
		t.Fatal("expected HasUpdate=false for dev build")
	}

	// 正式版本号应检测出更新并匹配当前平台资源
	Version = "v1.0.1"
	info, err = app.CheckUpdate()
	if err != nil {
		t.Fatalf("CheckUpdate release failed: %v", err)
	}
	if !info.HasUpdate {
		t.Fatal("expected HasUpdate=true")
	}
	if info.LatestVersion != "v1.2.0" || info.CurrentVersion != "v1.0.1" {
		t.Fatalf("unexpected versions: %+v", info)
	}
	wantAsset := expectedAssetName(runtime.GOOS)
	if wantAsset != "" && info.DownloadURL != "https://github.com/GitHub-hai/HopSock/releases/download/v1.2.0/"+wantAsset {
		t.Fatalf("expected DownloadURL for %s, got %q", wantAsset, info.DownloadURL)
	}
}

func TestValidateUpdateDownloadURL(t *testing.T) {
	valid := []string{
		"https://github.com/GitHub-hai/HopSock/releases/download/v1.0.6/hopsock-windows-amd64.exe",
		"https://objects.githubusercontent.com/github-production-release-asset-123/hopsock.exe",
		"https://release-assets.githubusercontent.com/asset/123",
	}
	for _, u := range valid {
		if err := validateUpdateDownloadURL(u); err != nil {
			t.Errorf("expected valid update URL %q, got err: %v", u, err)
		}
	}

	invalid := []string{
		"http://github.com/GitHub-hai/HopSock/releases/download/v1.0.6/hopsock.exe",
		"https://evil.example.com/hopsock.exe",
		"http://127.0.0.1:8080/hopsock.exe",
		"file:///C:/Windows/System32/cmd.exe",
	}
	for _, u := range invalid {
		if err := validateUpdateDownloadURL(u); err == nil {
			t.Errorf("expected error for untrusted update URL %q", u)
		}
	}
}

func TestValidateReleaseHTMLURL(t *testing.T) {
	repo := "https://github.com/GitHub-hai/HopSock"
	fallback := "https://github.com/GitHub-hai/HopSock/releases/latest"

	if got := validateReleaseHTMLURL("https://github.com/GitHub-hai/HopSock/releases/tag/v1.0.6", repo); got != "https://github.com/GitHub-hai/HopSock/releases/tag/v1.0.6" {
		t.Fatalf("expected valid release URL preserved, got %q", got)
	}
	for _, bad := range []string{
		"javascript:alert(1)",
		"ms-msdt:/id PCWDiagnostic",
		"https://evil.example.com/phish",
		"https://github.com/other/repo/releases/tag/v1.0.0",
	} {
		if got := validateReleaseHTMLURL(bad, repo); got != fallback {
			t.Fatalf("expected fallback for %q, got %q", bad, got)
		}
	}
}

func TestVerifyFileSHA256AndParseSums(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "hopsock.bin")
	payload := []byte("hopsock-release-binary")
	if err := os.WriteFile(binPath, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(payload)
	sum := hex.EncodeToString(digest[:])
	sumsFile := []byte("0000000000000000000000000000000000000000000000000000000000000000  other.zip\n" + sum + "  *hopsock-windows-amd64.exe\n")

	parsed, err := parseSHA256Sums(sumsFile, "hopsock-windows-amd64.exe")
	if err != nil {
		t.Fatalf("parseSHA256Sums failed: %v", err)
	}
	if err := verifyFileSHA256(binPath, parsed); err != nil {
		t.Fatalf("expected valid hash to verify, got: %v", err)
	}
	if err := verifyFileSHA256(binPath, "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"); err == nil {
		t.Fatal("expected verifyFileSHA256 to reject mismatched hash")
	}
}

func TestCleanupOldUpdateFileForExe(t *testing.T) {
	dir := t.TempDir()
	keepFile := filepath.Join(dir, "hopsock.exe")
	oldFile := keepFile + ".old"
	unrelatedOld := filepath.Join(dir, "unrelated.txt.old")

	if err := os.WriteFile(oldFile, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keepFile, []byte("cur"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(unrelatedOld, []byte("user-backup"), 0o600); err != nil {
		t.Fatal(err)
	}

	cleanupOldUpdateFileForExe(keepFile)

	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be removed", oldFile)
	}
	if _, err := os.Stat(keepFile); err != nil {
		t.Fatalf("expected %s to remain: %v", keepFile, err)
	}
	if _, err := os.Stat(unrelatedOld); err != nil {
		t.Fatalf("expected unrelated %s to remain: %v", unrelatedOld, err)
	}

	// 同名目录 <exe>.old 也不得被删除
	dirExe := filepath.Join(dir, "other.exe")
	oldDir := dirExe + ".old"
	if err := os.Mkdir(oldDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cleanupOldUpdateFileForExe(dirExe)
	if _, err := os.Stat(oldDir); err != nil {
		t.Fatalf("expected directory %s to remain: %v", oldDir, err)
	}
}

func TestExtractBinaryFromTarGz(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "hopsock-linux-amd64.tar.gz")

	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)
	payload := []byte("#!/bin/sh\necho hopsock\n")
	if err := tw.WriteHeader(&tar.Header{
		Name: "hopsock",
		Mode: 0o755,
		Size: int64(len(payload)),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(payload); err != nil {
		t.Fatal(err)
	}
	_ = tw.Close()
	_ = gzw.Close()

	if err := os.WriteFile(archivePath, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	outPath, err := extractBinaryFromTarGz(archivePath, dir)
	if err != nil {
		t.Fatalf("extractBinaryFromTarGz failed: %v", err)
	}
	defer os.Remove(outPath)

	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("extracted content mismatch: got %q", string(got))
	}
}
