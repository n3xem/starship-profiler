package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "利用可能なStarshipプロファイル一覧を表示",
	Long:  `利用可能なStarshipプロファイル一覧を表示します。`,
	Run: func(cmd *cobra.Command, args []string) {
		listProfiles()
	},
}

func listProfiles() {
	profilesDir := getProfilesDir()
	profiles, err := os.ReadDir(profilesDir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("プロファイルディレクトリが存在しません: %s\n", profilesDir)
			fmt.Println("最初にプロファイルを追加してください: starship-profiler add <profile> <file>")
			return
		}
		fmt.Printf("エラー: %v\n", err)
		return
	}

	if len(profiles) == 0 {
		fmt.Println("Starshipプロファイルが見つかりません")
		return
	}

	current := getCurrentProfile()
	fmt.Println("利用可能なStarshipプロファイル:")
	for _, profile := range profiles {
		if !profile.IsDir() {
			profileName := strings.TrimSuffix(profile.Name(), filepath.Ext(profile.Name()))
			marker := ""
			if profileName == current {
				marker = " (current)"
			}
			fmt.Printf("  - %s%s\n", profileName, marker)
		}
	}
}

func init() {
	rootCmd.AddCommand(listCmd)
}