package cmd

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"patterns/internal/db"
	"patterns/internal/embedding"
)

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search patterns by text similarity",
	RunE:  runSearch,
}

var (
	searchLimit int
	searchQuery string
)

func init() {
	searchCmd.Flags().StringVarP(&searchQuery, "query", "q", "", "Search text (required)")
	searchCmd.Flags().IntVarP(&searchLimit, "limit", "l", 10, "Number of results to return")
	_ = searchCmd.MarkFlagRequired("query")
	rootCmd.AddCommand(searchCmd)
}

func runSearch(cmd *cobra.Command, args []string) error {
	model := os.Getenv("OPENROUTER_EMBEDDINGS_MODEL")
	if model == "" {
		model = "openai/text-embedding-3-small"
	}

	slog.Info("generating embedding for query...", "model", model)
	result, err := embedding.Generate(searchQuery)
	if err != nil {
		return fmt.Errorf("generate embedding: %w", err)
	}
	slog.Info("embedding generated", "dims", len(result.Embedding))

	dbPath, err := resolveDBPath()
	if err != nil {
		return err
	}

	store := db.Open(dbPath)

	results, err := store.Search(result.Embedding, model, searchLimit)
	if err != nil {
		return fmt.Errorf("search: %w", err)
	}

	if len(results) == 0 {
		fmt.Println("No patterns found")
		return nil
	}

	for i, r := range results {
		relatedStr := formatRelated(r.Related)
		fmt.Printf("#%d [similarity=%.4f] id=%d | %s | updated=%s | related=[%s]\n",
			i+1, r.Similarity, r.ID, r.Situation,
			r.UpdatedAt,
			relatedStr,
		)
	}

	slog.Info("search completed", "results", len(results))
	return nil
}

func formatRelated(related []int64) string {
	if len(related) == 0 {
		return ""
	}
	parts := make([]string, len(related))
	for i, id := range related {
		parts[i] = fmt.Sprintf("%d", id)
	}
	return strings.Join(parts, ",")
}
