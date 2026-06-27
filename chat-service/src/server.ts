import express, { Request, Response } from "express";
import { HumanMessage } from "@langchain/core/messages";
import { SessionStore } from "./session/store";
import { MCPClient } from "./mcp/client";
import { buildAgent, logSuspiciousMessage, logConversationTimeline } from "./agent/graph";

export const app = express();
app.use(express.json());

let store: SessionStore;
let agent: ReturnType<typeof buildAgent>;

export function initApp(): void {
  const mcpServerURL = process.env.MCP_SERVER_URL ?? "http://mcp-server:8080";
  store = new SessionStore();

  const mcpClient = new MCPClient();
  mcpClient.connect(mcpServerURL).catch((err) => {
    console.error("Failed to connect to MCP server:", err);
  });

  agent = buildAgent(mcpClient);
}

function writeError(res: Response, code: number, error: string, message: string): void {
  res.status(code).json({ error, message });
}

app.get("/ping", (_req: Request, res: Response) => {
  res.json({ status: "ok" });
});

app.post("/chat", async (req: Request, res: Response) => {
  const { session_id, message } = req.body as {
    session_id?: string;
    message?: string;
  };

  if (!message || message.length > 2000) {
    writeError(res, 400, "message_too_long", "Message exceeds 2000 characters");
    return;
  }

  const sessionId = session_id ?? crypto.randomUUID();

  logSuspiciousMessage(message);

  const history = store.get(sessionId);
  const inputMessages = [...history, new HumanMessage(message)];

  try {
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 30_000);

    let result: Awaited<ReturnType<typeof agent.invoke>>;
    try {
      result = await agent.invoke(
        { messages: inputMessages },
        { signal: controller.signal }
      );
    } finally {
      clearTimeout(timeout);
    }

    const lastMessage = result.messages[result.messages.length - 1];
    const reply = String(lastMessage.content);

    store.set(sessionId, result.messages);
    logConversationTimeline(result.messages);

    res.json({ session_id: sessionId, reply });
  } catch (err: unknown) {
    if (err instanceof Error && err.name === "AbortError") {
      writeError(res, 504, "upstream_timeout", "Request timed out");
      return;
    }
    const errMessage = err instanceof Error ? err.message : "unknown";
    const isMCPError = errMessage.includes("MCP") || errMessage.includes("ECONNREFUSED");
    if (isMCPError) {
      writeError(res, 503, "service_unavailable", "MCP server unavailable");
      return;
    }
    console.error("[ERROR] /chat:", err);
    writeError(res, 500, "internal_error", "Internal server error");
  }
});

if (require.main === module) {
  initApp();
  const port = process.env.PORT ?? 3000;
  app.listen(port, () => console.log(`chat-service listening on :${port}`));
}
