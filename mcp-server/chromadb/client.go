package chromadb

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Document struct {
	ID       string
	Content  string
	Metadata map[string]string
}

type Client struct {
	chromaBaseURL  string
	geminiBaseURL  string
	apiKey         string
	embeddingModel string
	http           *http.Client
	collectionID   string
}

type Option func(*Client)

func WithGeminiBaseURL(url string) Option {
	return func(c *Client) { c.geminiBaseURL = url }
}

func WithEmbeddingModel(model string) Option {
	return func(c *Client) { c.embeddingModel = model }
}

func New(chromaBaseURL, apiKey string, opts ...Option) *Client {
	c := &Client{
		chromaBaseURL:  chromaBaseURL,
		geminiBaseURL:  "https://generativelanguage.googleapis.com",
		apiKey:         apiKey,
		embeddingModel: "text-embedding-004",
		http:           &http.Client{Timeout: 5 * time.Second},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// getOrCreateCollection fetches or creates the "knowledge_base" collection and
// caches its UUID so subsequent calls reuse it without an extra round-trip.
func (c *Client) getOrCreateCollection(ctx context.Context) (string, error) {
	if c.collectionID != "" {
		return c.collectionID, nil
	}

	body, _ := json.Marshal(map[string]interface{}{
		"name":           "knowledge_base",
		"get_or_create":  true,
	})
	url := fmt.Sprintf("%s/api/v1/collections", c.chromaBaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("chromadb get_or_create collection: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("chromadb collection decode: %w", err)
	}
	if result.ID == "" {
		return "", fmt.Errorf("chromadb returned empty collection ID")
	}
	c.collectionID = result.ID
	return c.collectionID, nil
}

func (c *Client) embedText(ctx context.Context, text string) ([]float32, error) {
	body, _ := json.Marshal(map[string]interface{}{
		"content": map[string]interface{}{
			"parts": []map[string]string{{"text": text}},
		},
	})
	url := fmt.Sprintf("%s/v1beta/models/%s:embedContent?key=%s", c.geminiBaseURL, c.embeddingModel, c.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gemini embed: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Embedding struct {
			Values []float32 `json:"values"`
		} `json:"embedding"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("gemini embed decode: %w", err)
	}
	return result.Embedding.Values, nil
}

func (c *Client) QueryDocuments(ctx context.Context, query string, nResults int) ([]string, error) {
	collID, err := c.getOrCreateCollection(ctx)
	if err != nil {
		return nil, err
	}

	vec, err := c.embedText(ctx, query)
	if err != nil {
		return nil, err
	}

	body, _ := json.Marshal(map[string]interface{}{
		"query_embeddings": [][]float32{vec},
		"n_results":        nResults,
	})
	url := fmt.Sprintf("%s/api/v1/collections/%s/query", c.chromaBaseURL, collID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("chromadb query: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Documents [][]string `json:"documents"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("chromadb query decode: %w", err)
	}
	if len(result.Documents) == 0 || len(result.Documents[0]) == 0 {
		return []string{}, nil
	}
	return result.Documents[0], nil
}

func (c *Client) AddDocuments(ctx context.Context, docs []Document) error {
	collID, err := c.getOrCreateCollection(ctx)
	if err != nil {
		return err
	}

	ids := make([]string, len(docs))
	documents := make([]string, len(docs))
	metadatas := make([]map[string]string, len(docs))
	embeddings := make([][]float32, len(docs))

	for i, d := range docs {
		ids[i] = d.ID
		documents[i] = d.Content
		metadatas[i] = d.Metadata
		vec, err := c.embedText(ctx, d.Content)
		if err != nil {
			return fmt.Errorf("embed doc %s: %w", d.ID, err)
		}
		embeddings[i] = vec
	}

	body, _ := json.Marshal(map[string]interface{}{
		"ids":        ids,
		"documents":  documents,
		"metadatas":  metadatas,
		"embeddings": embeddings,
	})
	url := fmt.Sprintf("%s/api/v1/collections/%s/add", c.chromaBaseURL, collID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("chromadb add: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("chromadb add status: %d", resp.StatusCode)
	}
	return nil
}
