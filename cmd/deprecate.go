package cmd

import (
	"fmt"
	"log/slog"

	"github.com/spf13/cobra"

	"patterns/internal/db"
)

var deprecateCmd = &cobra.Command{
	Use:   "deprecate",
	Short: "Deprecate a pattern by id",
	RunE:  runDeprecate,
}

var deprecateID int64

func init() {
	deprecateCmd.Flags().Int64VarP(&deprecateID, "id", "i", 0, "Pattern ID (required)")
	_ = deprecateCmd.MarkFlagRequired("id")
	rootCmd.AddCommand(deprecateCmd)
}

func runDeprecate(cmd *cobra.Command, args []string) error {
	dbPath, err := resolveDBPath()
	if err != nil {
		return err
	}

	store := db.Open(dbPath)

	if err := store.Deprecate(deprecateID); err != nil {
		return fmt.Errorf("deprecate: %w", err)
	}

	slog.Info("deprecated pattern", "id", deprecateID)
	fmt.Printf("Pattern %d deprecated\n", deprecateID)
	return nil
}
