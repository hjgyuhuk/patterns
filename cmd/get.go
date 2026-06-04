package cmd

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/spf13/cobra"

	"patterns/internal/db"
)

var getCmd = &cobra.Command{
	Use:   "get",
	Short: "Get pattern by id",
	RunE:  runGet,
}

var getID int64

func init() {
	getCmd.Flags().Int64VarP(&getID, "id", "i", 0, "Pattern ID (required)")
	_ = getCmd.MarkFlagRequired("id")
	rootCmd.AddCommand(getCmd)
}

func runGet(cmd *cobra.Command, args []string) error {
	dbPath, err := resolveDBPath()
	if err != nil {
		return err
	}

	store := db.Open(dbPath)

	result, err := store.GetByID(getID)
	if err != nil {
		return fmt.Errorf("get: %w", err)
	}

	relatedStr := ""
	if len(result.Related) > 0 {
		parts := make([]string, len(result.Related))
		for i, id := range result.Related {
			parts[i] = fmt.Sprintf("%d", id)
		}
		relatedStr = strings.Join(parts, ", ")
	}

	fmt.Printf("id: %d\n", result.ID)
	fmt.Printf("situation: %s\n", result.Situation)
	fmt.Printf("solution: %s\n", result.Solution)
	fmt.Printf("model: %s\n", result.Model)
	fmt.Printf("updated_at: %s\n", result.UpdatedAt)
	fmt.Printf("deprecated: %v\n", result.Deprecated)
	fmt.Printf("related: [%s]\n", relatedStr)

	slog.Info("get completed", "id", getID)
	return nil
}
