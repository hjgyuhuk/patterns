package db

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type Store struct {
	path string
}

func Open(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Insert(situation, solution, model string, embedding []float32) error {
	embedStr := formatEmbedding(embedding)
	sql := fmt.Sprintf(
		`INSERT INTO patterns (situation, solution, model, embedding, updated_at, deprecated) VALUES ('%s', '%s', '%s', %s, now(), false);`,
		escapeSQL(situation),
		escapeSQL(solution),
		escapeSQL(model),
		embedStr,
	)
	initSQL := ensureSchemaSQL() + sql
	return s.exec(initSQL)
}

func (s *Store) exec(sql string) error {
	cmd := exec.Command("duckdb", s.path, "-c", sql)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("duckdb exec: %w\n%s", err, out)
	}
	return nil
}

func ensureSchemaSQL() string {
	return `CREATE SEQUENCE IF NOT EXISTS seq_patterns_id START 1;
CREATE TABLE IF NOT EXISTS patterns (
	id INTEGER DEFAULT nextval('seq_patterns_id'),
	situation TEXT,
	solution TEXT,
	model TEXT,
	embedding FLOAT[1536],
	updated_at TIMESTAMP DEFAULT now(),
	deprecated BOOLEAN DEFAULT false,
	related INTEGER[]
);
`
}

func formatEmbedding(vec []float32) string {
	if len(vec) == 0 {
		return "NULL"
	}
	parts := make([]string, len(vec))
	for i, v := range vec {
		parts[i] = fmt.Sprintf("%f", v)
	}
	return fmt.Sprintf("[%s]", strings.Join(parts, ","))
}

func escapeSQL(s string) string {
	s = strings.ReplaceAll(s, "'", "''")
	return s
}

type SearchResult struct {
	ID         int64   `json:"id"`
	Situation  string  `json:"situation"`
	Solution   string  `json:"solution"`
	Model      string  `json:"model"`
	Similarity float64 `json:"similarity"`
	UpdatedAt  string  `json:"updated_at"`
	Deprecated bool    `json:"deprecated"`
	Related    []int64 `json:"related"`
}

func (s *Store) Search(embedding []float32, model string, limit int) ([]SearchResult, error) {
	embedStr := formatEmbedding(embedding)
	sql := fmt.Sprintf(`SELECT id, situation, solution, model, array_cosine_similarity(embedding, %s::FLOAT[1536]) AS similarity, updated_at, deprecated, related FROM patterns WHERE model = '%s' AND deprecated = false ORDER BY similarity DESC LIMIT %d;`, embedStr, escapeSQL(model), limit)
	cmd := exec.Command("duckdb", s.path, "-json", "-c", sql)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("duckdb query: %w\n%s", err, out)
	}
	var results []SearchResult
	if err := json.Unmarshal(out, &results); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	return results, nil
}

func (s *Store) GetByID(id int64) (SearchResult, error) {
	sql := fmt.Sprintf(`SELECT id, situation, solution, model, updated_at, deprecated, related FROM patterns WHERE id = %d;`, id)
	cmd := exec.Command("duckdb", s.path, "-json", "-c", sql)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return SearchResult{}, fmt.Errorf("duckdb query: %w\n%s", err, out)
	}
	var results []SearchResult
	if err := json.Unmarshal(out, &results); err != nil {
		return SearchResult{}, fmt.Errorf("parse json: %w", err)
	}
	if len(results) == 0 {
		return SearchResult{}, fmt.Errorf("pattern id=%d not found", id)
	}
	return results[0], nil
}

func (s *Store) Update(id int64, situation, solution, model string, embedding []float32) error {
	setClauses := []string{}
	if situation != "" {
		setClauses = append(setClauses, fmt.Sprintf("situation = '%s'", escapeSQL(situation)))
	}
	if solution != "" {
		setClauses = append(setClauses, fmt.Sprintf("solution = '%s'", escapeSQL(solution)))
	}
	if model != "" {
		setClauses = append(setClauses, fmt.Sprintf("model = '%s'", escapeSQL(model)))
	}
	if len(embedding) > 0 {
		setClauses = append(setClauses, fmt.Sprintf("embedding = %s", formatEmbedding(embedding)))
	}
	if len(setClauses) == 0 {
		return fmt.Errorf("nothing to update")
	}
	setClauses = append(setClauses, "updated_at = now()")
	sql := fmt.Sprintf("UPDATE patterns SET %s WHERE id = %d;", strings.Join(setClauses, ", "), id)
	return s.exec(sql)
}

func (s *Store) Deprecate(id int64) error {
	sql := fmt.Sprintf("UPDATE patterns SET deprecated = true, updated_at = now() WHERE id = %d;", id)
	return s.exec(sql)
}

func (s *Store) Relate(id, relatedID int64) error {
	sql := fmt.Sprintf("UPDATE patterns SET related = list_append(COALESCE(related, []), %d), updated_at = now() WHERE id = %d;", relatedID, id)
	return s.exec(sql)
}
