package mcpserver_test

import (
	"context"
	"testing"

	mcpserver "github.com/jardelkuhnen/chat-rag/mcp-server/mcp"
)

type fakeKBClient struct {
	results []string
}

func (f *fakeKBClient) QueryDocuments(ctx context.Context, query string, n int) ([]string, error) {
	return f.results, nil
}

func TestGetContext_returnsResults(t *testing.T) {
	client := &fakeKBClient{results: []string{"chunk one", "chunk two"}}
	handler := mcpserver.NewGetContextHandler(client)

	results, err := handler(context.Background(), "business hours")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
}

func TestGetContext_emptyResults(t *testing.T) {
	client := &fakeKBClient{results: []string{}}
	handler := mcpserver.NewGetContextHandler(client)

	results, err := handler(context.Background(), "unknown topic")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
}
