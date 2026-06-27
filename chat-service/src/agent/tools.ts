import { DynamicStructuredTool } from "@langchain/core/tools";
import { z } from "zod";
import { MCPClient } from "../mcp/client";

export function createGetContextTool(mcpClient: MCPClient): DynamicStructuredTool {
  return new DynamicStructuredTool({
    name: "get_context",
    description: "Busca informações relevantes na base de conhecimento",
    schema: z.object({
      query: z.string().describe("The search query"),
    }),
    func: async ({ query }: { query: string }) => {
      const result = (await mcpClient.callTool("get_context", { query })) as {
        content: Array<{ type: string; text: string }>;
      };
      const textContent = result.content.find((c) => c.type === "text");
      return textContent?.text ?? "[]";
    },
  });
}
