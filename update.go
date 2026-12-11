package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var (
	githubAPIBaseURL          = "https://api.github.com"
	allowLoopbackUpdateForTest bool
)

// UpdateInfo 描述 GitHub 最新版本检查结果及当前平台匹配到的下载直链。
type UpdateInfo struct {
	HasUpdate      bool   `json:"has_update"`
	CurrentVersion string `json:"current_version"`
	LatestVersion  string `json:"latest_version"`
	ReleaseNotes   string `json:"release_notes"`
	HTMLURL        string `json:"html_url"`
	DownloadURL    string `json:"download_url"`
}

// UpdateProgress 描述自更新下载与安装阶段进度。
type UpdateProgress struct {
	Percent    int    `json:"percent"`
	Downloaded int64  `json:"downloaded"`
	Total      int64  `json:"total"`
	Stage      string `json:"stage"`
	Message    string `json:"message"`
}

type githubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type githubRelease struct {
	TagName string        `json:"tag_name"`
	Body    string        `json:"body"`
	HTMLURL string        `json:"html_url"`
	Assets  []githubAsset `json:"assets"`
}

func cleanupOldUpdateFiles() {
	exePath, err := os.Executable()
	if err != nil {
		return
	}
	cleanupOldUpdateFilesInDir(filepath.Dir(exePath))
}

func cleanupOldUpdateFilesInDir(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(strings.ToLower(entry.Name()), ".old") {
			_ = os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
}

func parseGitHubRepo(repoURL string) (owner, repo string, err error) {
	u, err := url.Parse(strings.TrimSpace(repoURL))
	if err != nil {
		return "", "", fmt.Errorf("failed to parse repository URL: %w", err)
	}
	trimmed := strings.Trim(u.Path, "/")
	parts := strings.Split(trimmed, "/")
	if len(parts) < 2 {
		return "", "", fmt.Errorf("invalid GitHub repository path: %q", repoURL)
	}
	owner = strings.TrimSpace(parts[0])
	repo = strings.TrimSuffix(strings.TrimSpace(parts[1]), ".git")
	if owner == "" || repo == "" {
		return "", "", fmt.Errorf("unable to identify GitHub owner/repo: %q", repoURL)
	}
	return owner, repo, nil
}

func parseSemver(raw string) (parts []int, prerelease string, ok bool) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	if s == "" {
		return nil, "", false
	}
	if plusIdx := strings.IndexByte(s, '+'); plusIdx >= 0 {
		s = s[:plusIdx]
	}
	if dashIdx := strings.IndexByte(s, '-'); dashIdx >= 0 {
		prerelease = s[dashIdx+1:]
		s = s[:dashIdx]
	}
	if s == "" {
		return nil, "", false
	}
	segs := strings.Split(s, ".")
	parts = make([]int, len(segs))
	for i, seg := range segs {
		if seg == "" {
			return nil, "", false
		}
		n, err := strconv.Atoi(seg)
		if err != nil || n < 0 {
			return nil, "", false
		}
		parts[i] = n
	}
	return parts, prerelease, true
}

func isReleaseSemver(raw string) bool {
	_, _, ok := parseSemver(raw)
	return ok
}

func isNewerVersion(current, latest string) bool {
	curParts, curPre, curOK := parseSemver(current)
	latParts, latPre, latOK := parseSemver(latest)
	if !curOK || !latOK {
		return false
	}

	maxLen := len(curParts)
	if len(latParts) > maxLen {
		maxLen = len(latParts)
	}
	for i := 0; i < maxLen; i++ {
		var c, l int
		if i < len(curParts) {
			c = curParts[i]
		}
		if i < len(latParts) {
			l = latParts[i]
		}
		if l != c {
			return l > c
		}
	}

	// 同核心版本号下，正式版高于预发布版
	if curPre != "" && latPre == "" {
		return true
	}
	if curPre == "" && latPre != "" {
		return false
	}
	return latPre > curPre
}

func expectedAssetName(goos string) string {
	switch goos {
	case "windows":
		return "hopsock-windows-amd64.exe"
	case "linux":
		return "hopsock-linux-amd64.tar.gz"
	case "darwin":
		return "hopsock-macos-universal.zip"
	default:
		return ""
	}
}

func matchReleaseAsset(assets []githubAsset, goos string) string {
	target := expectedAssetName(goos)
	if target == "" {
		return ""
	}
	for _, asset := range assets {
		if strings.EqualFold(strings.TrimSpace(asset.Name), target) {
			return strings.TrimSpace(asset.BrowserDownloadURL)
		}
	}
	return ""
}

func matchChecksumAsset(assets []githubAsset) string {
	for _, asset := range assets {
		if strings.EqualFold(strings.TrimSpace(asset.Name), "SHA256SUMS.txt") {
			return strings.TrimSpace(asset.BrowserDownloadURL)
		}
	}
	return ""
}

func newUpdateHTTPClient(timeout time.Duration) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = http.ProxyFromEnvironment
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("too many update redirects")
			}
			return validateUpdateDownloadURL(req.URL.String())
		},
	}
}

func (a *App) emitUpdateProgress(p UpdateProgress) {
	if a.ctx == nil {
		return
	}
	runtime.EventsEmit(a.ctx, "update:progress", p)
}

// CheckUpdate 请求 GitHub Releases API 检测是否存在新版本。
func (a *App) CheckUpdate() (*UpdateInfo, error) {
	fallbackURL := strings.TrimRight(RepoURL, "/") + "/releases/latest"
	if !isReleaseSemver(Version) {
		return &UpdateInfo{
			HasUpdate:      false,
			CurrentVersion: Version,
			HTMLURL:        fallbackURL,
		}, nil
	}

	owner, repo, err := parseGitHubRepo(RepoURL)
	if err != nil {
		return nil, err
	}

	apiURL := fmt.Sprintf("%s/repos/%s/%s/releases/latest", strings.TrimRight(githubAPIBaseURL, "/"), owner, repo)
	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "HopSock/"+Version)

	client := newUpdateHTTPClient(5 * time.Second)
	resp, err := client.Do(req)
	if err != nil {
		a.appendGlobalLog("warn", "Update check failed: "+err.Error())
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		a.appendGlobalLog("warn", fmt.Sprintf("Update check failed: GitHub API returned HTTP %d", resp.StatusCode))
		return nil, fmt.Errorf("GitHub API returned HTTP %d", resp.StatusCode)
	}

	var rel githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2*1024*1024)).Decode(&rel); err != nil {
		a.appendGlobalLog("warn", "Update check failed: invalid release response: "+err.Error())
		return nil, fmt.Errorf("failed to parse GitHub Release response: %w", err)
	}

	htmlURL := validateReleaseHTMLURL(rel.HTMLURL, RepoURL)
	assetName := expectedAssetName(goruntime.GOOS)
	dlURL := matchReleaseAsset(rel.Assets, goruntime.GOOS)
	if dlURL != "" {
		if err := validateUpdateDownloadURL(dlURL); err != nil {
			a.appendGlobalLog("warn", "Rejected untrusted update download URL: "+err.Error())
			dlURL = ""
		}
	}
	sumURL := matchChecksumAsset(rel.Assets)
	if sumURL != "" {
		if err := validateUpdateDownloadURL(sumURL); err != nil {
			a.appendGlobalLog("warn", "Rejected untrusted update checksum URL: "+err.Error())
			sumURL = ""
		}
	}

	a.mu.Lock()
	a.latestReleaseURL = htmlURL
	a.latestDownloadURL = dlURL
	a.latestChecksumURL = sumURL
	a.latestAssetName = assetName
	a.mu.Unlock()

	latestTag := strings.TrimSpace(rel.TagName)
	hasUpdate := isNewerVersion(Version, rel.TagName)
	if hasUpdate {
		a.appendGlobalLog("info", fmt.Sprintf("Update available: %s -> %s", Version, latestTag))
	}

	return &UpdateInfo{
		HasUpdate:      hasUpdate,
		CurrentVersion: Version,
		LatestVersion:  latestTag,
		ReleaseNotes:   rel.Body,
		HTMLURL:        htmlURL,
		DownloadURL:    dlURL,
	}, nil
}

var allowedUpdateHosts = map[string]struct{}{
	"github.com":                           {},
	"objects.githubusercontent.com":        {},
	"release-assets.githubusercontent.com": {},
	"github-releases.githubusercontent.com": {},
}

func validateReleaseHTMLURL(rawURL, repoURL string) string {
	fallback := strings.TrimRight(repoURL, "/") + "/releases/latest"
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return fallback
	}
	u, err := url.Parse(trimmed)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || !strings.EqualFold(u.Hostname(), "github.com") {
		return fallback
	}
	owner, repo, err := parseGitHubRepo(repoURL)
	if err != nil {
		return fallback
	}
	prefix := "/" + strings.ToLower(owner) + "/" + strings.ToLower(repo) + "/"
	if !strings.HasPrefix(strings.ToLower(u.Path), prefix) {
		return fallback
	}
	return trimmed
}

func validateUpdateDownloadURL(rawURL string) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("invalid download URL: %w", err)
	}
	host := strings.ToLower(u.Hostname())
	switch strings.ToLower(u.Scheme) {
	case "https":
		if _, ok := allowedUpdateHosts[host]; ok {
			return nil
		}
		if allowLoopbackUpdateForTest && isLoopbackHost(host) {
			return nil
		}
		return fmt.Errorf("untrusted update download host: %s", host)
	case "http":
		if allowLoopbackUpdateForTest && isLoopbackHost(host) {
			return nil
		}
		return errors.New("only HTTPS download URLs are permitted")
	default:
		return fmt.Errorf("unsupported download URL scheme: %s", u.Scheme)
	}
}

func isLoopbackHost(host string) bool {
	if host == "127.0.0.1" || host == "localhost" || host == "::1" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

func parseSHA256Sums(data []byte, assetName string) (string, error) {
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		hashHex := strings.ToLower(strings.TrimSpace(fields[0]))
		name := strings.TrimPrefix(strings.TrimSpace(fields[len(fields)-1]), "*")
		name = filepath.Base(name)
		if strings.EqualFold(name, assetName) {
			if len(hashHex) != sha256.Size*2 {
				return "", fmt.Errorf("invalid sha256 length for %s", assetName)
			}
			if _, err := hex.DecodeString(hashHex); err != nil {
				return "", fmt.Errorf("invalid sha256 hex for %s: %w", assetName, err)
			}
			return hashHex, nil
		}
	}
	return "", fmt.Errorf("checksum entry for %s not found in SHA256SUMS.txt", assetName)
}

func (a *App) fetchExpectedSHA256(checksumURL, assetName string) (string, error) {
	if strings.TrimSpace(checksumURL) == "" {
		return "", errors.New("SHA256SUMS.txt is missing for this release; auto-update aborted")
	}
	if err := validateUpdateDownloadURL(checksumURL); err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodGet, checksumURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "HopSock/"+Version)

	client := newUpdateHTTPClient(15 * time.Second)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch SHA256SUMS.txt: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to fetch SHA256SUMS.txt (HTTP %d)", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return "", fmt.Errorf("failed to read SHA256SUMS.txt: %w", err)
	}
	return parseSHA256Sums(body, assetName)
}

func verifyFileSHA256(path, expectedHex string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open update file for checksum: %w", err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return fmt.Errorf("failed to compute SHA-256: %w", err)
	}
	actual := strings.ToLower(hex.EncodeToString(h.Sum(nil)))
	if subtle.ConstantTimeCompare([]byte(actual), []byte(strings.ToLower(expectedHex))) != 1 {
		return errors.New("update file SHA-256 verification failed; aborted")
	}
	return nil
}

// ApplyUpdate 下载并应用新版本（Windows/Linux 验证 SHA-256 后自动替换并重启，macOS 打开 Release 页面）。
func (a *App) ApplyUpdate(_ string) error {
	if !a.updating.CompareAndSwap(false, true) {
		return errors.New("update already in progress")
	}
	defer a.updating.Store(false)

	a.mu.Lock()
	releaseURL := a.latestReleaseURL
	cachedDownloadURL := a.latestDownloadURL
	cachedChecksumURL := a.latestChecksumURL
	cachedAssetName := a.latestAssetName
	a.mu.Unlock()
	if releaseURL == "" {
		releaseURL = strings.TrimRight(RepoURL, "/") + "/releases/latest"
	}

	cleanURL := strings.TrimSpace(cachedDownloadURL)
	if goruntime.GOOS == "darwin" || cleanURL == "" {
		if a.ctx != nil {
			runtime.BrowserOpenURL(a.ctx, releaseURL)
		}
		return nil
	}

	if err := validateUpdateDownloadURL(cleanURL); err != nil {
		a.appendGlobalLog("error", "Update aborted: "+err.Error())
		return err
	}
	if cachedAssetName == "" {
		cachedAssetName = expectedAssetName(goruntime.GOOS)
	}
	expectedHash, err := a.fetchExpectedSHA256(cachedChecksumURL, cachedAssetName)
	if err != nil {
		a.appendGlobalLog("error", "Update checksum fetch failed: "+err.Error())
		return err
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to resolve executable path: %w", err)
	}
	exeDir := filepath.Dir(exePath)

	downloadedPath, err := a.downloadUpdateFile(cleanURL, exeDir)
	if err != nil {
		a.appendGlobalLog("error", "Update download failed: "+err.Error())
		return err
	}
	if err := verifyFileSHA256(downloadedPath, expectedHash); err != nil {
		_ = os.Remove(downloadedPath)
		a.appendGlobalLog("error", "Update SHA-256 verification failed: "+err.Error())
		return err
	}

	var stagedPath string
	switch goruntime.GOOS {
	case "windows":
		if err := verifyWindowsPEHeader(downloadedPath); err != nil {
			_ = os.Remove(downloadedPath)
			return err
		}
		stagedPath = downloadedPath
	case "linux":
		a.emitUpdateProgress(UpdateProgress{
			Percent: 100,
			Stage:   "extracting",
			Message: "Extracting update package...",
		})
		extractedPath, err := extractBinaryFromTarGz(downloadedPath, exeDir)
		_ = os.Remove(downloadedPath)
		if err != nil {
			return err
		}
		if err := os.Chmod(extractedPath, 0o755); err != nil {
			_ = os.Remove(extractedPath)
			return fmt.Errorf("failed to chmod update binary: %w", err)
		}
		stagedPath = extractedPath
	default:
		_ = os.Remove(downloadedPath)
		if a.ctx != nil {
			runtime.BrowserOpenURL(a.ctx, releaseURL)
		}
		return nil
	}

	a.emitUpdateProgress(UpdateProgress{
		Percent: 100,
		Stage:   "installing",
		Message: "Installing update...",
	})

	oldPath := exePath + ".old"
	_ = os.Remove(oldPath)

	if err := os.Rename(exePath, oldPath); err != nil {
		_ = os.Remove(stagedPath)
		return fmt.Errorf("failed to backup current binary: %w", err)
	}

	if err := os.Rename(stagedPath, exePath); err != nil {
		_ = os.Rename(oldPath, exePath)
		_ = os.Remove(stagedPath)
		return fmt.Errorf("failed to replace binary: %w", err)
	}

	if goruntime.GOOS == "linux" {
		_ = os.Chmod(exePath, 0o755)
	}

	// 替换成功后先断开运行中的隧道、保存配置并释放单实例锁，再启动新进程
	a.DisconnectAll()
	a.saveCurrentConfig()
	a.releaseInstanceLock()

	a.emitUpdateProgress(UpdateProgress{
		Percent: 100,
		Stage:   "restarting",
		Message: "Update complete, restarting...",
	})

	cmd := exec.Command(exePath)
	cmd.Dir = exeDir
	if err := cmd.Start(); err != nil {
		_ = os.Rename(exePath, stagedPath)
		_ = os.Rename(oldPath, exePath)
		return fmt.Errorf("failed to start updated binary: %w", err)
	}

	a.isQuitting.Store(true)
	a.stopTray()
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
	return nil
}

func (a *App) downloadUpdateFile(downloadURL, targetDir string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, downloadURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "HopSock/"+Version)

	client := newUpdateHTTPClient(10 * time.Minute)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("update download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("update download failed (HTTP %d)", resp.StatusCode)
	}

	tmpFile, err := os.CreateTemp(targetDir, "hopsock-update-*.tmp")
	if err != nil {
		return "", fmt.Errorf("failed to create temp update file: %w", err)
	}
	tmpPath := tmpFile.Name()

	cleanupTmp := true
	defer func() {
		_ = tmpFile.Close()
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	total := resp.ContentLength
	var downloaded int64
	lastPercent := -1
	lastEmit := time.Time{}

	a.emitUpdateProgress(UpdateProgress{
		Percent:    0,
		Downloaded: 0,
		Total:      total,
		Stage:      "downloading",
		Message:    "Downloading update...",
	})

	buf := make([]byte, 32*1024)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := tmpFile.Write(buf[:n]); writeErr != nil {
				return "", fmt.Errorf("failed to write temp update file: %w", writeErr)
			}
			downloaded += int64(n)

			percent := 0
			if total > 0 {
				percent = int(downloaded * 100 / total)
				if percent > 99 {
					percent = 99
				}
			}
			now := time.Now()
			if percent != lastPercent || lastEmit.IsZero() || now.Sub(lastEmit) >= 120*time.Millisecond {
				lastPercent = percent
				lastEmit = now
				a.emitUpdateProgress(UpdateProgress{
					Percent:    percent,
					Downloaded: downloaded,
					Total:      total,
					Stage:      "downloading",
					Message:    "Downloading update...",
				})
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", fmt.Errorf("failed to read update stream: %w", readErr)
		}
	}

	if downloaded == 0 {
		return "", errors.New("downloaded update file is empty")
	}

	if err := tmpFile.Close(); err != nil {
		return "", fmt.Errorf("failed to save temp update file: %w", err)
	}

	a.emitUpdateProgress(UpdateProgress{
		Percent:    100,
		Downloaded: downloaded,
		Total:      total,
		Stage:      "downloading",
		Message:    "Download complete",
	})

	cleanupTmp = false
	return tmpPath, nil
}

func verifyWindowsPEHeader(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to verify update file: %w", err)
	}
	defer f.Close()

	var magic [2]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil {
		return errors.New("invalid update file format")
	}
	if !bytes.Equal(magic[:], []byte{'M', 'Z'}) {
		return errors.New("downloaded file is not a valid Windows executable")
	}
	return nil
}

func extractBinaryFromTarGz(archivePath, targetDir string) (string, error) {
	f, err := os.Open(archivePath)
	if err != nil {
		return "", fmt.Errorf("failed to open update archive: %w", err)
	}
	defer f.Close()

	gzr, err := gzip.NewReader(f)
	if err != nil {
		return "", fmt.Errorf("failed to parse gzip archive: %w", err)
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("failed to read tar archive: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		base := filepath.Base(hdr.Name)
		if base == "" || base == "." || base == ".." {
			continue
		}

		outFile, err := os.CreateTemp(targetDir, "hopsock-bin-*.tmp")
		if err != nil {
			return "", fmt.Errorf("failed to create temp extraction file: %w", err)
		}
		outPath := outFile.Name()

		const maxBinarySize = 256 * 1024 * 1024
		written, copyErr := io.Copy(outFile, io.LimitReader(tr, maxBinarySize+1))
		closeErr := outFile.Close()
		if copyErr != nil || closeErr != nil || written == 0 || written > maxBinarySize {
			_ = os.Remove(outPath)
			if copyErr != nil {
				return "", fmt.Errorf("failed to extract update binary: %w", copyErr)
			}
			if closeErr != nil {
				return "", fmt.Errorf("failed to save extracted binary: %w", closeErr)
			}
			return "", errors.New("extracted update file size is invalid")
		}
		return outPath, nil
	}

	return "", errors.New("no valid executable found in update archive")
}
