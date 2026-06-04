package cmd

import (
	"fmt"
	"log/slog"

	"github.com/spf13/cobra"

	"patterns/internal/db"
	"patterns/internal/embedding"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a pattern by id",
	RunE:  runUpdate,
}

var (
	updateID        int64
	updateSituation string
	updateSolution  string
)

func init() {
	updateCmd.Flags().Int64VarP(&updateID, "id", "i", 0, "Pattern ID (required)")
	updateCmd.Flags().StringVarP(&updateSituation, "situation", "s", "", "Situation description")
	updateCmd.Flags().StringVarP(&updateSolution, "solution", "o", "", "Solution description")
	_ = updateCmd.MarkFlagRequired("id")
	rootCmd.AddCommand(updateCmd)
}

func runUpdate(cmd *cobra.Command, args []string) error {
	dbPath, err := resolveDBPath()
	if err != nil {
		return err
	}

	store := db.Open(dbPath)

	var vec []float32
	var model string
	if updateSituation != "" || updateSolution != "" {
		slog.Info("generating embedding...")
		result, err := embedding.Generate(updateSituation + "\n" + updateSolution)
		if err != nil {
			return fmt.Errorf("generate embedding: %w", err)
		}
		vec = result.Embedding
		model = result.Model
		slog.Info("embedding generated", "model", model, "dims", len(vec))
	}

	if err := store.Update(updateID, updateSituation, updateSolution, model, vec); err != nil {
		return fmt.Errorf("update: %w", err)
	}

	slog.Info("updated pattern", "id", updateID)
	fmt.Printf("Pattern %d updated successfully\n", updateID)
	return nil
}
