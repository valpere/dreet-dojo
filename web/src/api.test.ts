import assert from "node:assert/strict";
import { test } from "node:test";
import { api, ApiError } from "./api.ts";

const reply = (status: number, body: string) => {
  globalThis.fetch = async () => new Response(body, { status });
};

test("an API error keeps its code", async () => {
  reply(409, '{"error":{"code":"no_active_attempt","message":"gone"}}');
  await assert.rejects(api.stats(), (e) => e instanceof ApiError && e.code === "no_active_attempt" && e.message === "gone");
});

test("a non-JSON failure reports the HTTP status", async () => {
  reply(503, "frontend is not built");
  await assert.rejects(api.stats(), (e) => e instanceof ApiError && e.code === "internal" && e.message === "HTTP 503");
});
