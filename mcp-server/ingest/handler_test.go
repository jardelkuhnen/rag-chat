package ingest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jardelkuhnen/chat-rag/mcp-server/chromadb"
	"github.com/jardelkuhnen/chat-rag/mcp-server/ingest"
)

type fakeClient struct {
	addedDocs []chromadb.Document
}

func (f *fakeClient) AddDocuments(ctx context.Context, docs []chromadb.Document) error {
	f.addedDocs = append(f.addedDocs, docs...)
	return nil
}
func (f *fakeClient) QueryDocuments(ctx context.Context, query string, n int) ([]string, error) {
	return nil, nil
}

func TestIngest_validPayload(t *testing.T) {
	client := &fakeClient{}
	h := ingest.New(client)

	payload := `{"documents":[{"content":"horários 9h-18h","metadata":{"source":"faq"}}]}`
	req := httptest.NewRequest(http.MethodPost, "/ingest", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
	var resp map[string]int
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["inserted"] != 1 {
		t.Errorf("expected inserted=1, got %d", resp["inserted"])
	}
	if len(client.addedDocs) != 1 {
		t.Errorf("expected 1 doc added, got %d", len(client.addedDocs))
	}
}

func TestIngest_emptyDocuments(t *testing.T) {
	h := ingest.New(&fakeClient{})
	req := httptest.NewRequest(http.MethodPost, "/ingest", bytes.NewBufferString(`{"documents":[]}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestIngest_invalidJSON(t *testing.T) {
	h := ingest.New(&fakeClient{})
	req := httptest.NewRequest(http.MethodPost, "/ingest", bytes.NewBufferString(`not json`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}
