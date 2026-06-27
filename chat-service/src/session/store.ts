import { BaseMessage } from "@langchain/core/messages";

const SESSION_TTL_MS = 30 * 60 * 1000;
const MAX_MESSAGES = 20;

interface Session {
  messages: BaseMessage[];
  lastAccessed: number;
}

export class SessionStore {
  private sessions: Map<string, Session> = new Map();
  private readonly maxCount: number;
  private evictionTimer: NodeJS.Timeout;
  private lastAccessTimeMs: number = 0;
  private accessCounterInMs: number = 0;

  constructor(maxCount?: number) {
    this.maxCount =
      maxCount ?? Number(process.env.SESSION_MAX_COUNT ?? 10000);
    this.evictionTimer = setInterval(() => this.evictExpired(), 60_000);
    this.evictionTimer.unref();
  }

  private getTimestamp(): number {
    const now = Date.now();
    if (now > this.lastAccessTimeMs) {
      this.lastAccessTimeMs = now;
      this.accessCounterInMs = 0;
    } else {
      this.accessCounterInMs++;
    }
    // Return: (timestamp << 16) | counter
    // This ensures sub-millisecond ordering while staying within safe integer range
    return (now << 16) | this.accessCounterInMs;
  }

  get(sessionId: string): BaseMessage[] {
    const session = this.sessions.get(sessionId);
    if (!session) return [];
    session.lastAccessed = this.getTimestamp();
    return session.messages;
  }

  set(sessionId: string, messages: BaseMessage[]): void {
    const isNew = !this.sessions.has(sessionId);
    if (isNew && this.sessions.size >= this.maxCount) {
      this.evictLeastRecentlyUsed();
    }
    const capped = messages.slice(-MAX_MESSAGES);
    const now = this.getTimestamp();
    this.sessions.set(sessionId, { messages: capped, lastAccessed: now });
  }

  size(): number {
    return this.sessions.size;
  }

  private evictExpired(): void {
    const cutoff = (Date.now() - SESSION_TTL_MS) << 16;
    for (const [id, session] of this.sessions) {
      if (session.lastAccessed < cutoff) {
        this.sessions.delete(id);
      }
    }
  }

  private evictLeastRecentlyUsed(): void {
    let oldestId: string | null = null;
    let oldestTime = Infinity;
    for (const [id, session] of this.sessions) {
      if (session.lastAccessed < oldestTime) {
        oldestTime = session.lastAccessed;
        oldestId = id;
      }
    }
    if (oldestId) {
      this.sessions.delete(oldestId);
    }
  }
}
