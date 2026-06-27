# Chat RAG MVP

Chatbot com Retrieval-Augmented Generation (RAG): o usuário envia uma pergunta e recebe uma resposta fundamentada em documentos da base de conhecimento interna.

## Como funciona

```
Usuário → POST /chat (chat-service)
            │
            ├─ LangGraph (createReactAgent + Gemini 2.0 Flash)
            │       │
            │       └─ Tool: get_context → MCP HTTP (mcp-server)
            │                                   │
            │                                   ├─ Gemini text-embedding-004
            │                                   └─ ChromaDB (vector search)
            │
            └─ Resposta ao usuário
```

---

## Arquitetura

```
┌─────────────────────────────────────────────────────────────────┐
│                        Docker Compose                           │
│                                                                 │
│  ┌─────────────────────┐      ┌──────────────────────────────┐  │
│  │    chat-service     │      │        mcp-server            │  │
│  │   Node.js / TS      │      │          Go 1.26             │  │
│  │                     │      │                              │  │
│  │  POST /chat         │ MCP  │  GET  /ping                  │  │
│  │  GET  /ping         │─────▶│  POST /ingest                │  │
│  │                     │ HTTP │  POST /mcp  (get_context)    │  │
│  │  ┌───────────────┐  │      │                              │  │
│  │  │  LangGraph    │  │      │  ┌────────────────────────┐  │  │
│  │  │  React Agent  │  │      │  │   ChromaDB Client      │  │  │
│  │  │  Gemini Flash │  │      │  │   + Gemini Embeddings  │  │  │
│  │  └───────────────┘  │      │  └────────────┬───────────┘  │  │
│  │  ┌───────────────┐  │      │               │              │  │
│  │  │ SessionStore  │  │      └───────────────┼──────────────┘  │
│  │  │ (LRU, 30 min) │  │                      │                 │
│  │  └───────────────┘  │      ┌───────────────▼──────────────┐  │
│  └─────────────────────┘      │         ChromaDB             │  │
│           :3000               │   (rede interna apenas)      │  │
│                               └──────────────────────────────┘  │
│  127.0.0.1:8080 (mcp-server)                                    │
└─────────────────────────────────────────────────────────────────┘

Redes:
  internal  →  chromadb + mcp-server + chat-service
  public    →  chat-service (:3000 exposto ao host)
```

### Componentes

| Componente | Tecnologia | Responsabilidade |
|---|---|---|
| **chat-service** | Node.js 20 / TypeScript | API HTTP, sessões, agente LangGraph |
| **mcp-server** | Go 1.26 | Ferramenta MCP `get_context`, ingestão, embeddings |
| **ChromaDB** | chromadb/chroma:0.6.3 | Armazenamento e busca vetorial |
| **Gemini 2.0 Flash** | Google AI | LLM para geração de respostas |
| **text-embedding-004** | Google AI | Embeddings para indexação e busca |

---

## Pré-requisitos

- Docker e Docker Compose v2
- Chave de API do Google Gemini (`GEMINI_API_KEY`)

## Configuração

```bash
cp .env.example .env
# Edite .env e defina GEMINI_API_KEY
```

## Subir o stack

```bash
docker-compose up --build -d
docker-compose ps   # aguardar todos os serviços "healthy"
```

---

## Exemplos de requests

### chat-service — `POST /chat`

**Pergunta com resposta na base de conhecimento:**

```bash
curl -s -X POST http://localhost:3000/chat \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "user-123",
    "message": "Quais são os horários de atendimento?"
  }' | jq .
```

```json
{
  "session_id": "user-123",
  "reply": "Nosso atendimento funciona de segunda a sexta, das 9h às 18h."
}
```

**Continuação de conversa (mesmo `session_id`):**

```bash
curl -s -X POST http://localhost:3000/chat \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "user-123",
    "message": "E aos sábados?"
  }' | jq .
```

```json
{
  "session_id": "user-123",
  "reply": "Sábados e domingos não há atendimento presencial, apenas pelo chat online."
}
```

**Pergunta sem informação na base:**

```bash
curl -s -X POST http://localhost:3000/chat \
  -H "Content-Type: application/json" \
  -d '{
    "session_id": "user-456",
    "message": "Como funciona viagem interplanetária?"
  }' | jq .
```

```json
{
  "session_id": "user-456",
  "reply": "Não tenho informações para sua consulta"
}
```

**Erros:**

```bash
# Mensagem muito longa (> 2000 chars) → 400
curl -s -X POST http://localhost:3000/chat \
  -H "Content-Type: application/json" \
  -d "{\"session_id\":\"s1\",\"message\":\"$(python3 -c 'print("x"*2001)')\"}" | jq .
# {"error":"message_too_long","message":"Message exceeds 2000 characters"}
```

**Health check:**

```bash
curl http://localhost:3000/ping
# {"status":"ok"}
```

---

### mcp-server — `POST /ingest`

**Adicionar documentos à base de conhecimento:**

```bash
curl -s -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{
    "documents": [
      {
        "content": "Oferecemos frete grátis para compras acima de R$ 200.",
        "metadata": { "source": "faq", "topic": "frete" }
      },
      {
        "content": "O prazo de troca é de 30 dias corridos após o recebimento.",
        "metadata": { "source": "faq", "topic": "troca" }
      }
    ]
  }' | jq .
```

```json
{
  "inserted": 2
}
```

**Validação — payload inválido:**

```bash
curl -s -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{"documents":[]}' | jq .
# {"error":"invalid_payload","message":"documents array must not be empty"}
```

**Health check:**

```bash
curl http://localhost:8080/ping
# {"status":"ok"}
```

---

## Sessões

- Cada conversa é identificada por `session_id` (gerado automaticamente se omitido)
- Histórico mantido em memória: até **20 mensagens** por sessão (janela deslizante)
- Expiração por inatividade: **30 minutos**
- Capacidade máxima: **10.000 sessões** simultâneas (LRU eviction)

## Segurança

- Prompt do sistema fixo em inicialização — nunca interpolado com input do usuário
- Mensagens do usuário enviadas apenas como `HumanMessage` (role-bounded)
- Respostas de erro sem stack traces ou internals
- ChromaDB acessível somente pela rede Docker interna

---

## Desenvolvimento

### Testes

```bash
# mcp-server (Go)
cd mcp-server && go test ./... -v

# chat-service (TypeScript)
cd chat-service && npm test
```

### Estrutura

```
chat-rag/
├── chat-service/
│   ├── src/
│   │   ├── server.ts          # Express: POST /chat, GET /ping
│   │   ├── agent/
│   │   │   ├── graph.ts       # LangGraph react agent + Gemini
│   │   │   └── tools.ts       # Tool get_context via MCP
│   │   ├── mcp/
│   │   │   └── client.ts      # MCP StreamableHTTP client
│   │   └── session/
│   │       └── store.ts       # SessionStore: LRU + TTL
│   └── Dockerfile
├── mcp-server/
│   ├── main.go                # Entry point + wiring
│   ├── mcp/server.go          # MCP StreamableHTTP server + get_context
│   ├── chromadb/client.go     # ChromaDB REST + Gemini embeddings
│   ├── ingest/handler.go      # POST /ingest + LoadSeed
│   ├── seed/seed.json         # Documentos FAQ iniciais
│   └── Dockerfile
├── docker-compose.yaml
├── .env.example
└── README.md
```
