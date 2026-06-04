package cmd

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"patterns/internal/db"
	"patterns/internal/embedding"
)

var insertCmd = &cobra.Command{
	Use:   "insert",
	Short: "Insert a pattern into the database",
	RunE:  runInsert,
}

var (
	situation string
	solution  string
)

func init() {
	insertCmd.Flags().StringVarP(&situation, "situation", "s", "", "Situation description (required)")
	insertCmd.Flags().StringVarP(&solution, "solution", "o", "", "Solution description (required)")
	_ = insertCmd.MarkFlagRequired("situation")
	_ = insertCmd.MarkFlagRequired("solution")
	rootCmd.AddCommand(insertCmd)
}

func runInsert(cmd *cobra.Command, args []string) error {
	slog.Info("generating embedding...")
	result, err := embedding.Generate(situation + "\n" + solution)
	if err != nil {
		return fmt.Errorf("generate embedding: %w", err)
	}
	slog.Info("embedding generated", "model", result.Model, "dims", len(result.Embedding))

	dbPath, err := resolveDBPath()
	if err != nil {
		return err
	}

	store := db.Open(dbPath)

	if err := store.Insert(situation, solution, result.Model, result.Embedding); err != nil {
		return fmt.Errorf("insert: %w", err)
	}

	slog.Info("inserted pattern", "situation", situation, "model", result.Model)
	fmt.Println("Pattern inserted successfully")
	return nil
}

func resolveDBPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir: %w", err)
	}
	path := filepath.Join(home, ".agents", "memory", "patterns.db")
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("create db dir: %w", err)
	}
	return path, nil
}
