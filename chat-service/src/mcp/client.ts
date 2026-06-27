import { Client } from "@modelcontextprotocol/sdk/client/index.js";
import { StreamableHTTPClientTransport } from "@modelcontextprotocol/sdk/client/streamableHttp.js";

export class MCPClient {
  private client: Client | null = null;

  async connect(url: string): Promise<void> {
    const transport = new StreamableHTTPClientTransport(new URL(`${url}/mcp`));
    this.client = new Client(
      { name: "chat-service", version: "1.0.0" },
      { capabilities: {} }
    );
    await this.client.connect(transport);
  }

  async callTool(
    name: string,
    args: Record<string, unknown>
  ): Promise<unknown> {
    if (!this.client) throw new Error("MCPClient not connected");
    return this.client.callTool({ name, arguments: args });
  }

  async disconnect(): Promise<void> {
    if (this.client) {
      await this.client.close();
      this.client = null;
    }
  }
}
