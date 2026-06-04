package cmd

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "patterns",
	Short: "Manage patterns in DuckDB",
}

func Execute() error {
	return rootCmd.Execute()
}
