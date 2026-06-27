package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/jardelkuhnen/chat-rag/mcp-server/chromadb"
)

type KnowledgeBaseClient interface {
	AddDocuments(ctx context.Context, docs []chromadb.Document) error
	QueryDocuments(ctx context.Context, query string, nResults int) ([]string, error)
}

type Handler struct {
	client KnowledgeBaseClient
}

func New(client KnowledgeBaseClient) *Handler {
	return &Handler{client: client}
}

type ingestRequest struct {
	Documents []struct {
		Content  string            `json:"content"`
		Metadata map[string]string `json:"metadata"`
	} `json:"documents"`
}

func writeError(w http.ResponseWriter, code int, errCode, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": errCode, "message": msg})
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req ingestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_payload", "Invalid JSON body")
		return
	}
	if len(req.Documents) == 0 {
		writeError(w, http.StatusBadRequest, "invalid_payload", "documents array must not be empty")
		return
	}

	docs := make([]chromadb.Document, len(req.Documents))
	for i, d := range req.Documents {
		docs[i] = chromadb.Document{
			ID:       deterministicID(d.Content),
			Content:  d.Content,
			Metadata: d.Metadata,
		}
	}

	if err := h.client.AddDocuments(r.Context(), docs); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "Failed to ingest documents")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"inserted": len(docs)})
}

func deterministicID(content string) string {
	h := sha256.Sum256([]byte(content))
	return fmt.Sprintf("%x", h[:8])
}

type seedDoc struct {
	Content  string            `json:"content"`
	Metadata map[string]string `json:"metadata"`
}

func LoadSeed(ctx context.Context, client KnowledgeBaseClient, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read seed file: %w", err)
	}
	var docs []seedDoc
	if err := json.Unmarshal(data, &docs); err != nil {
		return fmt.Errorf("parse seed file: %w", err)
	}
	if len(docs) == 0 {
		return nil
	}
	chromaDocs := make([]chromadb.Document, len(docs))
	for i, d := range docs {
		chromaDocs[i] = chromadb.Document{
			ID:       deterministicID(d.Content),
			Content:  d.Content,
			Metadata: d.Metadata,
		}
	}
	return client.AddDocuments(ctx, chromaDocs)
}
