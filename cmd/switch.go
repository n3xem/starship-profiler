package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var switchCmd = &cobra.Command{
	Use:   "switch <profile-name>",
	Short: "指定したStarshipプロファイルに切り替え",
	Long:  `指定したStarshipプロファイルに切り替えます。シンボリックリンクを使用して設定ファイルを切り替えます。`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		profileName := args[0]
		
		if err := switchProfile(profileName); err != nil {
			fmt.Printf("エラー: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Printf("✅ Starshipプロファイルを '%s' に切り替えました\n", profileName)
	},
}

func switchProfile(profileName string) error {
	profilesDir := getProfilesDir()
	profilePath := filepath.Join(profilesDir, profileName+starshipConfig.Extension)
	
	if _, err := os.Stat(profilePath); os.IsNotExist(err) {
		return fmt.Errorf("プロファイル '%s' が見つかりません", profileName)
	}

	targetPath := expandPath(starshipConfig.Path)
	
	// 既存のファイルやシンボリックリンクを削除
	if _, err := os.Lstat(targetPath); err == nil {
		if err := os.Remove(targetPath); err != nil {
			return fmt.Errorf("既存の設定ファイルを削除できません: %v", err)
		}
	}

	// 親ディレクトリが存在しない場合は作成
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return fmt.Errorf("ディレクトリを作成できません: %v", err)
	}

	// シンボリックリンクを作成
	if err := os.Symlink(profilePath, targetPath); err != nil {
		return fmt.Errorf("シンボリックリンクを作成できません: %v", err)
	}

	// 現在のプロファイルを記録
	if err := setCurrentProfile(profileName); err != nil {
		return fmt.Errorf("現在のプロファイルを記録できません: %v", err)
	}

	return nil
}

func init() {
	rootCmd.AddCommand(switchCmd)
}