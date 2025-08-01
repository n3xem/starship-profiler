package cmd

import (
	"os"
	"path/filepath"
	"strings"
)

// Starship設定情報
var starshipConfig = struct {
	Path      string
	Extension string
}{
	Path:      "~/.config/starship.toml",
	Extension: ".toml",
}

// プロファイルディレクトリのパスを取得
func getProfilesDir() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "./.profiles"
	}
	return filepath.Join(homeDir, ".config", "starship-profiler", "profiles")
}

// 状態ディレクトリのパスを取得
func getStateDir() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "./.state"
	}
	return filepath.Join(homeDir, ".config", "starship-profiler", "state")
}

// パスを展開（~を展開）
func expandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		return filepath.Join(homeDir, path[2:])
	}
	return path
}

// 現在のプロファイルを取得
func getCurrentProfile() string {
	stateDir := getStateDir()
	stateFile := filepath.Join(stateDir, "current")
	
	data, err := os.ReadFile(stateFile)
	if err != nil {
		return ""
	}
	
	return strings.TrimSpace(string(data))
}

// 現在のプロファイルを設定
func setCurrentProfile(profileName string) error {
	stateDir := getStateDir()
	if err := os.MkdirAll(stateDir, 0755); err != nil {
		return err
	}
	
	stateFile := filepath.Join(stateDir, "current")
	return os.WriteFile(stateFile, []byte(profileName), 0644)
}