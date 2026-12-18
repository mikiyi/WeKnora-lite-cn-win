//go:build !bindings

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

// desktopConfigRoot 从可执行文件所在目录向上查找 config/config.yaml。
// 只依据可执行文件位置而非工作目录，避免从不受信任的目录启动时加载恶意配置、密钥或数据库。
func desktopConfigRoot(execPath string) (string, bool) {
	dir := filepath.Dir(execPath)
	for {
		if hasDesktopConfig(dir) {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

func hasDesktopConfig(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "config", "config.yaml"))
	return err == nil
}

// loadDesktopEnv reads ENV_FILE when set, then root's .env.lite and .env.
// .env.lite is Lite's own overlay and wins on shared keys: godotenv does not
// overwrite a variable that is already set, so the repo's Docker/remote .env
// only fills in what Lite leaves unset. The packaged app has no .env.lite. The
// calls stay separate because Load returns early at a missing file.
func loadDesktopEnv(root string, found bool) error {
	if path := strings.TrimSpace(os.Getenv("ENV_FILE")); path != "" {
		if err := godotenv.Load(path); err != nil {
			return fmt.Errorf("load ENV_FILE %q: %w", path, err)
		}
	}
	if !found {
		return nil
	}
	_ = godotenv.Load(filepath.Join(root, ".env.lite"))
	_ = godotenv.Load(filepath.Join(root, ".env"))
	return nil
}
