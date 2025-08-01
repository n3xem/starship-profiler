package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var currentCmd = &cobra.Command{
	Use:   "current",
	Short: "現在のStarshipプロファイルを表示",
	Long:  `現在使用中のStarshipプロファイルを表示します。`,
	Run: func(cmd *cobra.Command, args []string) {
		showCurrentProfile()
	},
}

func showCurrentProfile() {
	current := getCurrentProfile()
	if current != "" {
		fmt.Printf("現在のStarshipプロファイル: %s\n", current)
	} else {
		fmt.Println("Starshipプロファイルは設定されていません")
	}
}

func init() {
	rootCmd.AddCommand(currentCmd)
}