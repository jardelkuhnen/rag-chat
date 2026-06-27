package chromadb_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jardelkuhnen/chat-rag/mcp-server/chromadb"
)

const testCollectionUUID = "test-uuid"

// stubServer returns a test server that handles:
//   - POST /api/v1/collections       → get_or_create collection, returns UUID
//   - POST /api/v1/collections/<uuid>/query
//   - POST /api/v1/collections/<uuid>/add
//   - POST /v1beta/models/text-embedding-004:embedContent (Gemini stub)
func stubServer(t *testing.T, handlers map[string]http.HandlerFunc) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h, ok := handlers[r.URL.Path]; ok {
			h(w, r)
			return
		}
		t.Logf("stub: unhandled path %s", r.URL.Path)
		http.NotFound(w, r)
	}))
}

func geminiEmbedHandler(vec []float32) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"embedding": map[string]interface{}{"values": vec},
		})
	}
}

func collectionCreateHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":   testCollectionUUID,
			"name": "knowledge_base",
		})
	}
}

func TestQueryDocuments_returnsChunks(t *testing.T) {
	embedCalls := 0
	queryCalls := 0

	srv := stubServer(t, map[string]http.HandlerFunc{
		"/v1beta/models/text-embedding-004:embedContent": func(w http.ResponseWriter, r *http.Request) {
			embedCalls++
			geminiEmbedHandler([]float32{0.1, 0.2, 0.3})(w, r)
		},
		"/api/v1/collections": collectionCreateHandler(),
		"/api/v1/collections/" + testCollectionUUID + "/query": func(w http.ResponseWriter, r *http.Request) {
			queryCalls++
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"documents": [][]string{{"chunk one", "chunk two"}},
			})
		},
	})
	defer srv.Close()

	c := chromadb.New(srv.URL, "fake-key", chromadb.WithGeminiBaseURL(srv.URL))
	results, err := c.QueryDocuments(context.Background(), "test query", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0] != "chunk one" {
		t.Errorf("expected 'chunk one', got %q", results[0])
	}
	if embedCalls != 1 {
		t.Errorf("expected 1 embed call, got %d", embedCalls)
	}
	if queryCalls != 1 {
		t.Errorf("expected 1 query call, got %d", queryCalls)
	}
}

func TestQueryDocuments_emptyResult(t *testing.T) {
	srv := stubServer(t, map[string]http.HandlerFunc{
		"/v1beta/models/text-embedding-004:embedContent": geminiEmbedHandler([]float32{0.1}),
		"/api/v1/collections":                            collectionCreateHandler(),
		"/api/v1/collections/" + testCollectionUUID + "/query": func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"documents": [][]string{{}},
			})
		},
	})
	defer srv.Close()

	c := chromadb.New(srv.URL, "fake-key", chromadb.WithGeminiBaseURL(srv.URL))
	results, err := c.QueryDocuments(context.Background(), "unknown", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
}

func TestAddDocuments_callsChromaAdd(t *testing.T) {
	addCalled := false
	srv := stubServer(t, map[string]http.HandlerFunc{
		"/v1beta/models/text-embedding-004:embedContent": geminiEmbedHandler([]float32{0.1}),
		"/api/v1/collections":                            collectionCreateHandler(),
		"/api/v1/collections/" + testCollectionUUID + "/add": func(w http.ResponseWriter, r *http.Request) {
			addCalled = true
			w.WriteHeader(http.StatusCreated)
		},
	})
	defer srv.Close()

	c := chromadb.New(srv.URL, "fake-key", chromadb.WithGeminiBaseURL(srv.URL))
	err := c.AddDocuments(context.Background(), []chromadb.Document{
		{ID: "doc1", Content: "hello world", Metadata: map[string]string{"source": "test"}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !addCalled {
		t.Error("expected ChromaDB /add to be called")
	}
}
