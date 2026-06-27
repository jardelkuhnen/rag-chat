package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type QueryClient interface {
	QueryDocuments(ctx context.Context, query string, nResults int) ([]string, error)
}

type GetContextHandlerFunc func(ctx context.Context, query string) ([]string, error)

func NewGetContextHandler(client QueryClient) GetContextHandlerFunc {
	return func(ctx context.Context, query string) ([]string, error) {
		return client.QueryDocuments(ctx, query, 5)
	}
}

func NewMCPHandler(client QueryClient, baseURL string) http.Handler {
	s := server.NewMCPServer("mcp-server", "1.0.0")

	tool := mcp.NewTool("get_context",
		mcp.WithDescription("Busca informações relevantes na base de conhecimento"),
		mcp.WithString("query",
			mcp.Required(),
			mcp.Description("The search query to find relevant knowledge"),
		),
	)

	getCtxHandler := NewGetContextHandler(client)
	s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		query, ok := req.GetArguments()["query"].(string)
		if !ok || query == "" {
			return mcp.NewToolResultError("query parameter is required"), nil
		}
		chunks, err := getCtxHandler(ctx, query)
		if err != nil {
			return mcp.NewToolResultError("failed to query knowledge base"), nil
		}
		if len(chunks) == 0 {
			return mcp.NewToolResultText("[]"), nil
		}
		result, _ := json.Marshal(chunks)
		return mcp.NewToolResultText(string(result)), nil
	})

	return server.NewSSEServer(s, server.WithBaseURL(baseURL))
}
