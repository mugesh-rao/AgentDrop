package index

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Embedder produces a vector for one passage or query and identifies its model.
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
	ModelID() string
}

var embeddingClient = &http.Client{Timeout: 30 * time.Second}

// OllamaEmbedder calls Ollama's /api/embeddings endpoint. Its zero value uses
// http://127.0.0.1:11434 and nomic-embed-text.
type OllamaEmbedder struct {
	BaseURL string
	Model   string
	Client  *http.Client
}

func (e OllamaEmbedder) ModelID() string {
	if e.Model == "" {
		return "nomic-embed-text"
	}
	return e.Model
}

func (e OllamaEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	baseURL := e.BaseURL
	if baseURL == "" {
		baseURL = "http://127.0.0.1:11434"
	}
	endpoint := strings.TrimRight(baseURL, "/") + "/api/embeddings"
	var response struct {
		Embedding []float32 `json:"embedding"`
	}
	payload := map[string]string{"model": e.ModelID(), "prompt": text}
	if err := requestEmbedding(ctx, e.Client, endpoint, "", payload, &response); err != nil {
		return nil, fmt.Errorf("ollama: %w", err)
	}
	if norm := vectorNorm(response.Embedding); norm == 0 {
		return nil, fmt.Errorf("ollama: invalid embedding vector")
	}
	return response.Embedding, nil
}

// APIEmbedder calls an OpenAI-compatible embeddings endpoint. BaseURL can be
// a server root, an API base such as https://api.openai.com/v1, or the full
// embeddings endpoint. The default model is text-embedding-3-small.
type APIEmbedder struct {
	BaseURL string
	APIKey  string
	Model   string
	Client  *http.Client
}

func (e APIEmbedder) ModelID() string {
	if e.Model == "" {
		return "text-embedding-3-small"
	}
	return e.Model
}

func (e APIEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	baseURL := e.BaseURL
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	endpoint, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("embedding API: invalid base URL: %w", err)
	}
	endpoint.Path = strings.TrimRight(endpoint.Path, "/")
	switch {
	case endpoint.Path == "":
		endpoint.Path = "/v1/embeddings"
	case !strings.HasSuffix(endpoint.Path, "/embeddings"):
		endpoint.Path += "/embeddings"
	}
	var response struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	payload := map[string]string{"model": e.ModelID(), "input": text, "encoding_format": "float"}
	if err := requestEmbedding(ctx, e.Client, endpoint.String(), e.APIKey, payload, &response); err != nil {
		return nil, fmt.Errorf("embedding API: %w", err)
	}
	if len(response.Data) != 1 || vectorNorm(response.Data[0].Embedding) == 0 {
		return nil, fmt.Errorf("embedding API: expected one valid embedding vector")
	}
	return response.Data[0].Embedding, nil
}

func requestEmbedding(ctx context.Context, client *http.Client, endpoint, apiKey string, payload map[string]string, response any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode embedding request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create embedding request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	if client == nil {
		client = embeddingClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send embedding request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("embedding request returned HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(response); err != nil {
		return fmt.Errorf("decode embedding response: %w", err)
	}
	return nil
}
