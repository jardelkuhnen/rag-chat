import { HumanMessage } from "@langchain/core/messages";
import { MCPClient } from "../mcp/client";

jest.mock("@langchain/google-genai", () => ({
  ChatGoogleGenerativeAI: jest.fn().mockImplementation(() => ({})),
}));

jest.mock("@langchain/langgraph/prebuilt", () => ({
  createReactAgent: jest.fn().mockReturnValue({
    invoke: jest.fn(),
  }),
}));

const makeMockMCPClient = (chunks: string[]): MCPClient => {
  const mock = {
    connect: jest.fn(),
    disconnect: jest.fn(),
    callTool: jest.fn().mockResolvedValue({
      content: [{ type: "text", text: JSON.stringify(chunks) }],
    }),
  } as unknown as MCPClient;
  return mock;
};

describe("buildAgent", () => {
  it("returns an object with an invoke method", () => {
    const { buildAgent } = require("../agent/graph");
    const mockClient = makeMockMCPClient([]);
    const agent = buildAgent(mockClient);
    expect(typeof agent.invoke).toBe("function");
  });
});

describe("createGetContextTool", () => {
  it("calls mcpClient.callTool with get_context and the query", async () => {
    const mockClient = makeMockMCPClient(["some context"]);
    const { createGetContextTool } = require("../agent/tools");
    const tool = createGetContextTool(mockClient);
    await tool.invoke({ query: "business hours" });
    expect(mockClient.callTool).toHaveBeenCalledWith("get_context", {
      query: "business hours",
    });
  });
});
