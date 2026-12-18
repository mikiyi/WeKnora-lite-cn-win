package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/handler"
	"github.com/Tencent/WeKnora/internal/logger"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/mod/semver"
)

type githubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type githubRelease struct {
	TagName string        `json:"tag_name"`
	HTMLURL string        `json:"html_url"`
	Assets  []githubAsset `json:"assets"`
}

const weknoraReleaseAPIURL = "https://api.github.com/repos/mikiyi/WeKnora-lite-cn-win/releases/latest"

func checkUpdate(ctx context.Context, currentVersion string, showUpToDate bool, autoDownload bool) {
	go func() {
		if currentVersion == "unknown" || currentVersion == "" {
			if showUpToDate {
				wailsruntime.MessageDialog(ctx, wailsruntime.MessageDialogOptions{
					Type:          wailsruntime.InfoDialog,
					Title:         "检查更新",
					Message:       "无法确定当前版本，无法检查更新。",
					Buttons:       []string{"确定"},
					DefaultButton: "确定",
				})
			}
			return
		}

		if !strings.HasPrefix(currentVersion, "v") {
			currentVersion = "v" + currentVersion
		}

		client := &http.Client{Timeout: 10 * time.Second}
		req, err := http.NewRequest("GET", weknoraReleaseAPIURL, nil)
		if err != nil {
			logger.Warnf(context.Background(), "Check update failed: %v", err)
			return
		}

		// Add User-Agent header which is required/recommended by GitHub API
		req.Header.Set("User-Agent", "WeKnora-Lite-Desktop-App")

		// Add Authorization header if GITHUB_TOKEN is present to increase rate limit
		if token := os.Getenv("GITHUB_TOKEN"); token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		resp, err := client.Do(req)
		if err != nil {
			logger.Warnf(context.Background(), "Check update failed: %v", err)
			if showUpToDate {
				wailsruntime.MessageDialog(ctx, wailsruntime.MessageDialogOptions{
					Type:          wailsruntime.ErrorDialog,
					Title:         "检查更新失败",
					Message:       fmt.Sprintf("连接 GitHub 检查更新失败：\n%v", err),
					Buttons:       []string{"确定"},
					DefaultButton: "确定",
				})
			}
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusNotFound {
			logger.Infof(context.Background(), "No release found at %s", weknoraReleaseAPIURL)
			if showUpToDate {
				wailsruntime.MessageDialog(ctx, wailsruntime.MessageDialogOptions{
					Type:          wailsruntime.InfoDialog,
					Title:         "检查更新",
					Message:       "当前还没有发布可用的更新版本。",
					Buttons:       []string{"确定"},
					DefaultButton: "确定",
				})
			}
			return
		}

		if resp.StatusCode != http.StatusOK {
			logger.Warnf(context.Background(), "GitHub API returned status code: %d", resp.StatusCode)
			if showUpToDate {
				msg := fmt.Sprintf("GitHub API 返回了异常状态码：%d", resp.StatusCode)
				if resp.StatusCode == 403 {
					msg = "GitHub API 调用频率超限，请稍后重试。"
				}
				wailsruntime.MessageDialog(ctx, wailsruntime.MessageDialogOptions{
					Type:          wailsruntime.ErrorDialog,
					Title:         "检查更新失败",
					Message:       msg,
					Buttons:       []string{"确定"},
					DefaultButton: "确定",
				})
			}
			return
		}

		var release githubRelease
		if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
			logger.Warnf(context.Background(), "Failed to parse release info: %v", err)
			return
		}

		latestVersion := release.TagName
		if !strings.HasPrefix(latestVersion, "v") {
			latestVersion = "v" + latestVersion
		}

		if semver.IsValid(latestVersion) && semver.IsValid(currentVersion) {
			if semver.Compare(latestVersion, currentVersion) > 0 {
				assetURL, assetName := findBestAsset(release.Assets, runtime.GOARCH)

				if autoDownload && assetURL != "" {
					// Silent download in background
					downloadAndInstall(ctx, assetURL, assetName, currentVersion, latestVersion, true)
					return
				}

				msg := fmt.Sprintf("WeKnora Lite 有新版本可用！\n\n当前版本：%s\n最新版本：%s\n\n是否现在下载？", currentVersion, latestVersion)
				choice, _ := wailsruntime.MessageDialog(ctx, wailsruntime.MessageDialogOptions{
					Type:          wailsruntime.InfoDialog,
					Title:         "发现新版本",
					Message:       msg,
					Buttons:       []string{"下载", "取消"},
					DefaultButton: "下载",
				})
				if choice == "下载" {
					if assetURL != "" {
						downloadAndInstall(ctx, assetURL, assetName, currentVersion, latestVersion, false)
					} else {
						// Fallback to opening the release page if no specific asset is found
						wailsruntime.BrowserOpenURL(ctx, release.HTMLURL)
					}
				}
				return
			}
		}

		if showUpToDate {
			wailsruntime.MessageDialog(ctx, wailsruntime.MessageDialogOptions{
				Type:          wailsruntime.InfoDialog,
				Title:         "已是最新版本",
				Message:       fmt.Sprintf("当前已是最新版本的 WeKnora Lite。\n\n当前版本：%s", currentVersion),
				Buttons:       []string{"确定"},
				DefaultButton: "确定",
			})
		}
	}()
}

func findBestAsset(assets []githubAsset, goarch string) (string, string) {
	archKeyword := ""
	switch goarch {
	case "amd64":
		archKeyword = "amd64"
	case "arm64":
		archKeyword = "arm64"
	}

	// Windows 桌面版只能执行 .exe 安装器，避免把 zip 等压缩包误当成安装程序。
	pick := func(match func(name string) bool) (string, string) {
		for _, asset := range assets {
			name := strings.ToLower(asset.Name)
			if !strings.HasSuffix(name, ".exe") {
				continue
			}
			if match(name) {
				return asset.BrowserDownloadURL, asset.Name
			}
		}
		return "", ""
	}
	if archKeyword != "" {
		if url, name := pick(func(n string) bool {
			return strings.Contains(n, archKeyword) && (strings.Contains(n, "installer") || strings.Contains(n, "setup"))
		}); url != "" {
			return url, name
		}
		if url, name := pick(func(n string) bool { return strings.Contains(n, archKeyword) }); url != "" {
			return url, name
		}
	}
	return pick(func(string) bool { return true })
}

func downloadAndInstall(ctx context.Context, url string, filename string, currentVersion string, latestVersion string, silent bool) {
	tempDir := os.TempDir()
	savePath := filepath.Join(tempDir, filename)

	go func() {
		logger.Infof(context.Background(), "Starting download from %s to %s", url, savePath)
		resp, err := http.Get(url)
		if err != nil {
			logger.Warnf(context.Background(), "Download failed: %v", err)
			if !silent {
				wailsruntime.MessageDialog(ctx, wailsruntime.MessageDialogOptions{
					Type:          wailsruntime.ErrorDialog,
					Title:         "下载失败",
					Message:       fmt.Sprintf("下载更新失败：\n%v", err),
					Buttons:       []string{"确定"},
					DefaultButton: "确定",
				})
			}
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			logger.Warnf(context.Background(), "Download failed, server returned status: %d", resp.StatusCode)
			if !silent {
				wailsruntime.MessageDialog(ctx, wailsruntime.MessageDialogOptions{
					Type:          wailsruntime.ErrorDialog,
					Title:         "下载失败",
					Message:       fmt.Sprintf("服务器返回状态码：%d", resp.StatusCode),
					Buttons:       []string{"确定"},
					DefaultButton: "确定",
				})
			}
			return
		}

		out, err := os.Create(savePath)
		if err != nil {
			logger.Warnf(context.Background(), "Failed to create file for download: %v", err)
			if !silent {
				wailsruntime.MessageDialog(ctx, wailsruntime.MessageDialogOptions{
					Type:          wailsruntime.ErrorDialog,
					Title:         "保存失败",
					Message:       fmt.Sprintf("保存更新文件失败：\n%v", err),
					Buttons:       []string{"确定"},
					DefaultButton: "确定",
				})
			}
			return
		}
		defer out.Close()

		_, err = io.Copy(out, resp.Body)
		if err != nil {
			logger.Warnf(context.Background(), "Error occurred during download copying: %v", err)
			if !silent {
				wailsruntime.MessageDialog(ctx, wailsruntime.MessageDialogOptions{
					Type:          wailsruntime.ErrorDialog,
					Title:         "下载出错",
					Message:       fmt.Sprintf("下载过程中发生错误：\n%v", err),
					Buttons:       []string{"确定"},
					DefaultButton: "确定",
				})
			}
			return
		}

		logger.Infof(context.Background(), "Download completed successfully: %s", savePath)

		// Prompt user to restart
		choice, _ := wailsruntime.MessageDialog(ctx, wailsruntime.MessageDialogOptions{
			Type:          wailsruntime.InfoDialog,
			Title:         "更新已就绪",
			Message:       fmt.Sprintf("WeKnora Lite %s 已下载完成。\n\n是否立即重启并安装新版本？", latestVersion),
			Buttons:       []string{"立即重启", "稍后"},
			DefaultButton: "立即重启",
		})

		if choice == "立即重启" {
			applyUpdateAndRestart(ctx, savePath)
		}
	}()
}

// desktopAboutVersion 优先使用构建脚本注入的 handler.Version，否则尝试读取仓库根目录 VERSION（本地 wails dev 等未带 ldflags 时）。
func desktopAboutVersion() string {
	if v := strings.TrimSpace(handler.Version); v != "" && v != "unknown" {
		return v
	}
	for _, p := range []string{
		"VERSION",
		filepath.Join("..", "..", "VERSION"),
		filepath.Join("..", "..", "..", "VERSION"),
	} {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if v := strings.TrimSpace(string(b)); v != "" {
			return v
		}
	}
	return "unknown"
}

// applyUpdateAndRestart 在 Windows 上运行下载好的安装程序并重启应用。
func applyUpdateAndRestart(ctx context.Context, savePath string) {
	if !strings.HasSuffix(strings.ToLower(savePath), ".exe") {
		logger.Warnf(context.Background(), "Unsupported update file: %s", savePath)
		return
	}
	scriptPath := filepath.Join(os.TempDir(), "weknora_update.bat")
	execPath, err := os.Executable()
	if err != nil {
		logger.Warnf(context.Background(), "Failed to get executable path: %v", err)
		return
	}
	scriptContent := fmt.Sprintf(`@echo off
timeout /t 2 /nobreak
start /wait "" "%s" /S
start "" "%s"
del "%%~f0"
`, savePath, execPath)
	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		logger.Warnf(context.Background(), "Failed to write update script: %v", err)
		return
	}
	cmd := exec.Command("cmd.exe", "/C", "start", "/b", scriptPath)
	if err := cmd.Start(); err != nil {
		logger.Warnf(context.Background(), "Failed to start update script: %v", err)
		return
	}
	wailsruntime.Quit(ctx)
}
