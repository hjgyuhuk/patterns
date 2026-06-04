package embedding

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Response struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

type Result struct {
	Embedding []float32
	Model     string
}

func Generate(text string) (*Result, error) {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("OPENROUTER_API_KEY not set")
	}

	endpoint := os.Getenv("OPENROUTER_EMBEDDINGS_URL")
	if endpoint == "" {
		endpoint = "https://openrouter.ai/api/v1/embeddings"
	}

	model := os.Getenv("OPENROUTER_EMBEDDINGS_MODEL")
	if model == "" {
		model = "openai/text-embedding-3-small"
	}

	body, _ := json.Marshal(map[string]any{
		"model":           model,
		"input":           text,
		"encoding_format": "float",
	})

	req, _ := http.NewRequest("POST", endpoint, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("api error %d: %s", resp.StatusCode, respBody)
	}

	var result Response
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	if len(result.Data) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}

	return &Result{
		Embedding: result.Data[0].Embedding,
		Model:     model,
	}, nil
}
