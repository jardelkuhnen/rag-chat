import request from "supertest";
import { app, initApp } from "../server";
import { MCPClient } from "../mcp/client";

// Mock LangGraph agent
jest.mock("../agent/graph", () => ({
  buildAgent: jest.fn(() => ({
    invoke: jest.fn().mockResolvedValue({
      messages: [
        { _getType: () => "human", content: "test" },
        { _getType: () => "ai", content: "Nosso atendimento é de 9h às 18h." },
      ],
    }),
  })),
  logSuspiciousMessage: jest.fn(),
  logConversationTimeline: jest.fn(),
}));

jest.mock("../mcp/client", () => ({
  MCPClient: jest.fn().mockImplementation(() => ({
    connect: jest.fn().mockResolvedValue(undefined),
    callTool: jest.fn(),
    disconnect: jest.fn(),
  })),
}));

beforeAll(() => {
  initApp();
});

describe("GET /ping", () => {
  it("returns 200 with status ok", async () => {
    const res = await request(app).get("/ping");
    expect(res.status).toBe(200);
    expect(res.body).toEqual({ status: "ok" });
  });
});

describe("POST /chat", () => {
  it("returns 200 with reply and session_id", async () => {
    const res = await request(app)
      .post("/chat")
      .send({ session_id: "s1", message: "Qual o horário?" });
    expect(res.status).toBe(200);
    expect(res.body.session_id).toBe("s1");
    expect(typeof res.body.reply).toBe("string");
    expect(res.body.reply.length).toBeGreaterThan(0);
  });

  it("returns 400 when message exceeds 2000 chars", async () => {
    const res = await request(app)
      .post("/chat")
      .send({ session_id: "s1", message: "x".repeat(2001) });
    expect(res.status).toBe(400);
    expect(res.body.error).toBe("message_too_long");
  });

  it("returns 400 when message is missing", async () => {
    const res = await request(app).post("/chat").send({ session_id: "s1" });
    expect(res.status).toBe(400);
    expect(res.body.error).toBe("message_too_long");
  });
});
