import { BaseMessage } from "@langchain/core/messages";

const SESSION_TTL_MS = 30 * 60 * 1000;
const MAX_MESSAGES = 20;

/** Module-level monotonic counter for LRU ordering (never overflows in practice). */
let _accessOrder = 0;

interface Session {
  messages: BaseMessage[];
  /** Monotonic counter value set on every access — used for LRU ordering. */
  lastAccessed: number;
  /** Real timestamp (Date.now()) set on every access — used for TTL expiry. */
  lastAccessedAt: number;
}

export class SessionStore {
  private sessions: Map<string, Session> = new Map();
  private readonly maxCount: number;
  private evictionTimer: NodeJS.Timeout;

  constructor(maxCount?: number) {
    this.maxCount =
      maxCount ?? Number(process.env.SESSION_MAX_COUNT ?? 10000);
    this.evictionTimer = setInterval(() => this.evictExpired(), 60_000);
    this.evictionTimer.unref();
  }

  get(sessionId: string): BaseMessage[] {
    const session = this.sessions.get(sessionId);
    if (!session) return [];
    session.lastAccessed = ++_accessOrder;
    session.lastAccessedAt = Date.now();
    return session.messages;
  }

  set(sessionId: string, messages: BaseMessage[]): void {
    const isNew = !this.sessions.has(sessionId);
    if (isNew && this.sessions.size >= this.maxCount) {
      this.evictLeastRecentlyUsed();
    }
    const capped = messages.slice(-MAX_MESSAGES);
    this.sessions.set(sessionId, {
      messages: capped,
      lastAccessed: ++_accessOrder,
      lastAccessedAt: Date.now(),
    });
  }

  size(): number {
    return this.sessions.size;
  }

  private evictExpired(): void {
    const cutoff = Date.now() - SESSION_TTL_MS;
    for (const [id, session] of this.sessions) {
      if (session.lastAccessedAt < cutoff) {
        this.sessions.delete(id);
      }
    }
  }

  private evictLeastRecentlyUsed(): void {
    let oldestId: string | null = null;
    let oldestOrder = Infinity;
    for (const [id, session] of this.sessions) {
      if (session.lastAccessed < oldestOrder) {
        oldestOrder = session.lastAccessed;
        oldestId = id;
      }
    }
    if (oldestId) {
      this.sessions.delete(oldestId);
    }
  }
}
