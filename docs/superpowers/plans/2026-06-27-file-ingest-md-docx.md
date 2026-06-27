# Plano: Ingestão de documentos .md e .docx

## Contexto

O endpoint `POST /ingest` atual aceita apenas texto puro em JSON. O objetivo é permitir upload de arquivos `.md` e `.docx` completos, com extração de texto e **chunking automático** antes de indexar no ChromaDB — sem quebrar o endpoint JSON existente.

PDF está explicitamente fora do escopo desta implementação.

---

## Decisões de design

| Decisão | Escolha | Motivo |
|---|---|---|
| Endpoint | Novo `POST /ingest/file` (multipart/form-data) | Mantém `/ingest` intocado; contratos distintos |
| Parser .docx | `github.com/gomutex/godocx` (Apache 2.0) | Leve, extração de parágrafos simples, sem CGo |
| Parser .md | Leitura direta como texto puro (`io.ReadAll`) | Sintaxe Markdown não prejudica qualidade do embedding |
| Chunk size | 1500 chars / 150 chars de overlap | ~375 tokens — dentro do limite do `text-embedding-004` |
| ID do chunk | `sha256(filename + ":" + chunkIndex)[:8]` | Estável entre re-ingestões; evita colisão entre chunks do mesmo conteúdo |

---

## Arquivos a criar / modificar

```
mcp-server/
  document/               ← NOVO pacote (sem dependência HTTP)
    parser.go             ← ParseMarkdown, ParseDocx, paragraphText
    parser_test.go
    chunker.go            ← ChunkMarkdown, ChunkDocx, chunkID, docID, applyOverlap
    chunker_test.go

  ingest/
    handler.go            ← SEM alteração
    filehandler.go        ← NOVO: FileHandler, ServeHTTP, parseAndChunk
    filehandler_test.go   ← NOVO: testes com fakeClient e multipart

  main.go                 ← +2 linhas: NewFileHandler + registrar rota
  go.mod                  ← promover godocx de indirect → direct
```

---

## Fluxo do novo endpoint

```
POST /ingest/file (multipart/form-data)
  fields: file (required), source (optional), topic (optional)
      │
      ├─ Validar extensão (.md | .docx) → 400 se inválida
      ├─ io.ReadAll do arquivo
      ├─ ParseMarkdown(data) → string
      │   ou ParseDocx(data) → []string (parágrafos)
      ├─ ChunkMarkdown / ChunkDocx → []Chunk{ID, Content, Index}
      ├─ Montar []chromadb.Document com metadata enriquecida
      └─ client.AddDocuments(ctx, docs)
          │
          └─ Gemini embeddings + ChromaDB /add
              │
              └─ 200 {"filename":"...", "chunks":N, "inserted":N}
```

---

## Chunking

**Markdown** — primário: quebrar em seções por headings (`^#{1,3} `); secundário: por `\n\n`; fallback: corte forçado em 1500 chars.

**DOCX** — iterar parágrafos extraídos pelo godocx, acumular até 1500 chars, flush como chunk. Tabelas ignoradas na v1.

**Overlap** — os últimos 150 chars do chunk N são prefixados no chunk N+1 via `applyOverlap`.

---

## Tipos e assinaturas principais

```go
// document/chunker.go
type Chunk struct {
    ID      string // sha256(filename+":"+index)[:8]
    Content string
    Index   int
}

type ChunkConfig struct {
    ChunkSize    int // default 1500
    ChunkOverlap int // default 150
}

func ChunkMarkdown(text, filename string, cfg ChunkConfig) []Chunk
func ChunkDocx(paragraphs []string, filename string, cfg ChunkConfig) []Chunk
func DefaultChunkConfig() ChunkConfig

// document/parser.go
func ParseMarkdown(data []byte) (string, error)
func ParseDocx(data []byte) ([]string, error)  // retorna parágrafos

// ingest/filehandler.go
type FileHandler struct { client KnowledgeBaseClient; cfg document.ChunkConfig }

func NewFileHandler(client KnowledgeBaseClient) *FileHandler
func (h *FileHandler) ServeHTTP(w http.ResponseWriter, r *http.Request)
func (h *FileHandler) parseAndChunk(data []byte, filename, source, topic string) ([]chromadb.Document, error)
```

---

## Metadata por chunk

```go
map[string]string{
    "source":      source,              // form field ou filename
    "topic":       topic,               // form field ou ""
    "filename":    "guia.md",
    "doc_id":      sha256(filename)[:8],// identifica o arquivo inteiro
    "chunk_index": "3",
    "chunk_total": "7",
    "file_type":   "md",               // ou "docx"
}
```

---

## Erros do novo endpoint

| Situação | HTTP | error code |
|---|---|---|
| Campo `file` ausente | 400 | `missing_file` |
| Extensão não suportada (.pdf, .txt…) | 400 | `unsupported_file_type` |
| Falha ao parsear o arquivo | 422 | `parse_error` |
| Falha ao adicionar no ChromaDB | 500 | `internal_error` |

---

## Testes

**`document/parser_test.go`**
- `TestParseMarkdown_returnsRawText` — input MD → string igual ao input
- `TestParseMarkdown_empty` — bytes vazios → string vazia, sem erro
- `TestParseDocx_extractsParagraphs` — DOCX criado via godocx em memória → 3 parágrafos corretos
- `TestParseDocx_invalidBytes` — bytes inválidos → erro retornado

**`document/chunker_test.go`**
- `TestChunkMarkdown_singleSection` — texto < limite → 1 chunk
- `TestChunkMarkdown_headingBoundaries` — 3 headings → 3 chunks com IDs estáveis
- `TestChunkMarkdown_oversizeSection` — seção > 1500 chars → nenhum chunk excede o limite
- `TestChunkMarkdown_overlapContent` — início do chunk[1] contém sufixo do chunk[0]
- `TestChunkDocx_groupsParagraphs` — 10 parágrafos curtos → 1 chunk
- `TestChunkDocx_overflowsToNextChunk` — parágrafos excedem limite → 2 chunks corretos
- `TestChunkID_stable` — mesmo filename+index → mesmo ID; índice diferente → ID diferente

**`ingest/filehandler_test.go`** (usa `fakeClient` do handler_test.go)
- `TestFileHandler_markdownUpload` — multipart com .md → 200, metadata correta
- `TestFileHandler_docxUpload` — multipart com .docx mínimo → 200, parágrafos indexados
- `TestFileHandler_reingestionIdempotent` — mesmo arquivo 2x → IDs idênticos
- `TestFileHandler_unsupportedExtension` — .pdf → 400 `unsupported_file_type`
- `TestFileHandler_missingFile` — sem campo file → 400 `missing_file`

---

## Verificação final

```bash
cd mcp-server
go test ./...         # todos os pacotes (incluindo novos)
go vet ./...
go build .
```

Exemplo de request após implementado:

```bash
curl -s -X POST http://localhost:8080/ingest/file \
  -F "file=@docs/faq.md" \
  -F "source=faq" \
  -F "topic=atendimento" | jq .
# {"filename":"faq.md","chunks":4,"inserted":4}

curl -s -X POST http://localhost:8080/ingest/file \
  -F "file=@docs/manual.docx" \
  -F "source=manual" | jq .
# {"filename":"manual.docx","chunks":12,"inserted":12}
```
