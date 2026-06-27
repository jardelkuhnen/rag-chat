# Chat RAG — Design Spec

**Date:** 2026-06-27  
**Status:** Approved

---

## Overview

A chatbot application that receives text messages via REST endpoint, interprets user intent using Gemini LLM, queries a vector knowledge base (ChromaDB) via a Golang MCP server, and returns a contextually relevant response. First MVP supports text-only interactions; future iterations will add audio and video.

---

## Architecture

```
POST /chat
  { session_id, message }
        │
        ▼
┌─────────────────────────────┐
│   chat-service (Node.js/TS) │
│                             │
│  ┌─────────────────────┐    │
│  │  LangGraph          │    │
│  │  createReactAgent   │    │
│  │  + Gemini LLM       │    │
│  │  + tool: get_context│    │
│  └────────┬────────────┘    │
│           │ MCP HTTP/SSE    │
│  ┌────────▼────────────┐    │
│  │  MCP Client         │    │
│  └─────────────────────┘    │
│                             │
│  Session Store (in-memory)  │
│  Map<sessionId, messages[]> │
└─────────────┬───────────────┘
              │ HTTP/SSE (MCP protocol)
              ▼
┌─────────────────────────────┐
│   mcp-server (Golang)       │
│                             │
│  Tool: get_context(query)   │
│  POST /ingest               │
└─────────────┬───────────────┘
              │ HTTP REST
              ▼
┌─────────────────────────────┐
│   ChromaDB                  │
│   Collection: knowledge_base│
│   Embedding: gemini-embed-2 │
└─────────────────────────────┘
```

**Request flow:**
1. Client sends `{ session_id, message }` to `POST /chat`
2. Service loads session history from in-memory store (creates new session if not found)
3. `createReactAgent` processes: Gemini decides whether to call `get_context` → MCP server searches ChromaDB → relevant documents returned
4. If ChromaDB returns no relevant results, Gemini responds with the default message via system prompt instruction
5. Response is returned to client; session history is updated; full conversation timeline is logged to console

---

## Use Cases

**UC01 — Context found:**  
User asks about business hours → agent calls `get_context` → MCP finds relevant documents → Gemini generates response with the found information.

**UC02 — Context not found:**  
User asks about business hours → agent calls `get_context` → MCP returns empty array → Gemini responds: `"Não tenho informações para sua consulta"`.

---

## API Contracts

### Chat Service — `POST /chat`

```json
// Request
{
  "session_id": "abc-123",
  "message": "Liste os horários de atendimento"
}

// Response
{
  "session_id": "abc-123",
  "reply": "Nosso atendimento funciona de segunda a sexta, das 9h às 18h."
}
```

### MCP Server — Tool `get_context`

Exposed via MCP protocol (HTTP/SSE). Registered automatically by LangGraph when connecting to the MCP server.

```
name:        get_context
description: Busca informações relevantes na base de conhecimento
input:       { query: string }
output:      string[] — array of relevant text chunks, or empty array if none found
```

### MCP Server — `POST /ingest`

Standard HTTP endpoint (not an MCP tool) for adding documents to ChromaDB.

```json
// Request
{
  "documents": [
    {
      "content": "Nosso atendimento funciona de segunda a sexta, das 9h às 18h.",
      "metadata": { "source": "faq", "topic": "horarios" }
    }
  ]
}

// Response
{ "inserted": 1 }
```

---

## Session Management

- Each request includes a `session_id` string
- The chat-service maintains an in-memory `Map<sessionId, BaseMessage[]>` 
- If `session_id` is not found, a new session is created automatically
- Sessions are ephemeral — they are lost on server restart
- At the end of each agent run, the full conversation timeline is logged: `[system] → [human] → [tool_call] → [tool_result] → [ai]`

---

## Project Structure

```
chat-rag/
├── chat-service/                  # Node.js / TypeScript
│   ├── src/
│   │   ├── server.ts              # Express app, route POST /chat
│   │   ├── agent/
│   │   │   ├── graph.ts           # createReactAgent + Gemini
│   │   │   └── tools.ts           # MCP tool get_context registration
│   │   ├── mcp/
│   │   │   └── client.ts          # MCP HTTP/SSE client
│   │   └── session/
│   │       └── store.ts           # In-memory session store
│   ├── package.json
│   ├── tsconfig.json
│   └── Dockerfile
│
├── mcp-server/                    # Golang
│   ├── main.go                    # Entry point
│   ├── mcp/
│   │   └── server.go              # MCP HTTP/SSE server + get_context tool
│   ├── chromadb/
│   │   └── client.go              # ChromaDB REST client
│   ├── ingest/
│   │   └── handler.go             # POST /ingest + seed loader
│   ├── seed/
│   │   └── seed.json              # Sample documents (business hours, FAQ)
│   └── Dockerfile
│
└── docker-compose.yaml            # All three services
```

---

## Key Dependencies

| Service | Library | Purpose |
|---|---|---|
| chat-service | `@langchain/langgraph` | Agent orchestration |
| chat-service | `@langchain/google-genai` | Gemini LLM + embeddings |
| chat-service | `@modelcontextprotocol/sdk` | MCP client (HTTP/SSE) |
| chat-service | `express` | REST server |
| mcp-server | `mark3labs/mcp-go` | MCP server (HTTP/SSE) |
| mcp-server | `amikos-tech/chroma-go` | ChromaDB client |

---

## Error Handling

| Scenario | Behavior |
|---|---|
| ChromaDB returns no results (UC02) | Gemini returns default message via system prompt instruction |
| MCP server unavailable | chat-service returns HTTP 503 |
| `session_id` not found | New session created automatically |
| Gemini API error | HTTP 500 returned, error logged |
| `/ingest` invalid payload | mcp-server returns HTTP 400 |

---

## Deployment

**Docker Compose services:**

| Service | Internal Port | Depends On |
|---|---|---|
| chromadb | 8000 | — |
| mcp-server | 8080 | chromadb |
| chat-service | 3000 | mcp-server |

Startup order: `chromadb` → `mcp-server` (runs seed on startup) → `chat-service`.

**Environment variables:**

| Variable | Service | Description |
|---|---|---|
| `GEMINI_API_KEY` | chat-service | Gemini LLM (`gemini-2.0-flash`) API key |
| `GEMINI_API_KEY` | mcp-server | Gemini embedding (`gemini-embedding-2`) API key |
| `MCP_SERVER_URL` | chat-service | URL of mcp-server (e.g. `http://mcp-server:8080`) |
| `CHROMADB_URL` | mcp-server | URL of ChromaDB (e.g. `http://chromadb:8000`) |

---

## Out of Scope (MVP)

- Telegram / WhatsApp integration (future)
- Audio and video message support (future)
- Session persistence across server restarts (future)
- Authentication / authorization
- Multiple ChromaDB collections
