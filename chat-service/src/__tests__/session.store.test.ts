import { HumanMessage, AIMessage, BaseMessage } from "@langchain/core/messages";
import { SessionStore } from "../session/store";

const makeMsg = (text: string): BaseMessage => new HumanMessage(text);

describe("SessionStore", () => {
  it("returns empty array for unknown session", () => {
    const store = new SessionStore(100);
    expect(store.get("unknown")).toEqual([]);
  });

  it("stores and retrieves messages", () => {
    const store = new SessionStore(100);
    const msgs = [makeMsg("hello"), new AIMessage("world")];
    store.set("s1", msgs);
    expect(store.get("s1")).toHaveLength(2);
  });

  it("caps messages at 20 (sliding window — oldest dropped)", () => {
    const store = new SessionStore(100);
    const msgs = Array.from({ length: 25 }, (_, i) => makeMsg(`msg ${i}`));
    store.set("s1", msgs);
    const result = store.get("s1");
    expect(result).toHaveLength(20);
    expect((result[0] as HumanMessage).content).toBe("msg 5");
    expect((result[19] as HumanMessage).content).toBe("msg 24");
  });

  it("evicts oldest session when at max capacity", () => {
    const store = new SessionStore(3);
    store.set("s1", [makeMsg("a")]);
    store.set("s2", [makeMsg("b")]);
    store.set("s3", [makeMsg("c")]);

    // access s1 and s2 to make s1 the most recently accessed
    store.get("s1");
    store.get("s2");

    // adding s4 should evict the least recently accessed (s3)
    store.set("s4", [makeMsg("d")]);
    expect(store.size()).toBe(3);
    expect(store.get("s3")).toEqual([]); // evicted
    expect(store.get("s4")).toHaveLength(1);
  });

  it("does not expose internal error details on get", () => {
    const store = new SessionStore(100);
    expect(() => store.get("nonexistent")).not.toThrow();
  });
});
