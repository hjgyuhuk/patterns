package cmd

import (
	"fmt"
	"log/slog"

	"github.com/spf13/cobra"

	"patterns/internal/db"
)

var relateCmd = &cobra.Command{
	Use:   "relate",
	Short: "Add a related pattern id",
	RunE:  runRelate,
}

var (
	relateID      int64
	relatedTarget int64
)

func init() {
	relateCmd.Flags().Int64VarP(&relateID, "id", "i", 0, "Pattern ID (required)")
	relateCmd.Flags().Int64VarP(&relatedTarget, "related", "r", 0, "Related pattern ID (required)")
	_ = relateCmd.MarkFlagRequired("id")
	_ = relateCmd.MarkFlagRequired("related")
	rootCmd.AddCommand(relateCmd)
}

func runRelate(cmd *cobra.Command, args []string) error {
	dbPath, err := resolveDBPath()
	if err != nil {
		return err
	}

	store := db.Open(dbPath)

	if err := store.Relate(relateID, relatedTarget); err != nil {
		return fmt.Errorf("relate: %w", err)
	}

	slog.Info("related pattern", "id", relateID, "related", relatedTarget)
	fmt.Printf("Pattern %d now related to %d\n", relateID, relatedTarget)
	return nil
}
