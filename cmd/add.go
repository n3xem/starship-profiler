package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <profile-name> <file-path>",
	Short: "新しいStarshipプロファイルを追加",
	Long:  `指定したstarship.tomlファイルを新しいプロファイルとして追加します。既存のファイルをコピーして管理します。`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		profileName := args[0]
		filePath := args[1]
		
		if err := addProfile(profileName, filePath); err != nil {
			fmt.Printf("エラー: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Printf("✅ Starshipプロファイル '%s' を追加しました\n", profileName)
	},
}

func addProfile(profileName, filePath string) error {
	// ファイルが存在するかチェック
	expandedPath := expandPath(filePath)
	if _, err := os.Stat(expandedPath); os.IsNotExist(err) {
		return fmt.Errorf("ファイルが見つかりません: %s", expandedPath)
	}

	profilesDir := getProfilesDir()
	
	// プロファイルディレクトリを作成
	if err := os.MkdirAll(profilesDir, 0755); err != nil {
		return fmt.Errorf("ディレクトリを作成できません: %v", err)
	}

	// プロファイルファイルのパス
	profilePath := filepath.Join(profilesDir, profileName+starshipConfig.Extension)
	
	// 既存のプロファイルをチェック
	if _, err := os.Stat(profilePath); err == nil {
		return fmt.Errorf("プロファイル '%s' は既に存在します", profileName)
	}

	// ファイルをコピー
	if err := copyFile(expandedPath, profilePath); err != nil {
		return fmt.Errorf("ファイルをコピーできません: %v", err)
	}

	return nil
}

func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

func init() {
	rootCmd.AddCommand(addCmd)
}