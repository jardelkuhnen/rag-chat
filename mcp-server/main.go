package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jardelkuhnen/chat-rag/mcp-server/chromadb"
	"github.com/jardelkuhnen/chat-rag/mcp-server/ingest"
	mcpserver "github.com/jardelkuhnen/chat-rag/mcp-server/mcp"
)

func pingHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"status":"ok"}`)
}

func main() {
	chromaURL      := getenv("CHROMADB_URL", "http://chromadb:8000")
	geminiKey      := os.Getenv("GEMINI_API_KEY")
	embeddingModel := getenv("GEMINI_EMBEDDING_MODEL", "text-embedding-004")

	client := chromadb.New(chromaURL, geminiKey, chromadb.WithEmbeddingModel(embeddingModel))

	log.Println("loading seed documents...")
	if err := ingest.LoadSeed(context.Background(), client, "seed/seed.json"); err != nil {
		log.Printf("seed warning: %v", err)
	}

	ingestHandler := ingest.New(client)
	mcpHandler := mcpserver.NewMCPHandler(client)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", pingHandler)
	mux.HandleFunc("POST /ingest", ingestHandler.ServeHTTP)
	mux.Handle("/", mcpHandler)

	log.Println("mcp-server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
