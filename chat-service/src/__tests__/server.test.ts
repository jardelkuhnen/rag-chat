import request from "supertest";
import { app } from "../server";

describe("GET /ping", () => {
  it("returns 200 with status ok", async () => {
    const res = await request(app).get("/ping");
    expect(res.status).toBe(200);
    expect(res.body).toEqual({ status: "ok" });
  });
});
