package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "starship-profiler",
	Short: "Starshipプロファイル管理ツール",
	Long: `starship-profiler は Starship の設定プロファイル管理を簡単にするツールです。
複数のstarship.tomlプロファイルを管理し、簡単に切り替えることができます。`,
	Version: "1.0.0",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}