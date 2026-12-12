import assert from "node:assert/strict";
import { test } from "node:test";
import { diagnosticOffset, formatTime, hotkey, parseMarkdown, parseInline } from "./logic.ts";

test("formatTime", () => {
  assert.equal(formatTime(0), "0:00");
  assert.equal(formatTime(65.9), "1:05");
  assert.equal(formatTime(-3), "0:00");
  assert.equal(formatTime(3601), "60:01");
});

test("parseMarkdown keeps paragraphs, lists and fences", () => {
  assert.deepEqual(parseMarkdown("Do `x`.\nNow.\n\n- a\n- b\n\n```go\nvar i int\n\n```\n"), [
    { kind: "p", text: "Do `x`. Now." },
    { kind: "ul", items: ["a", "b"] },
    { kind: "pre", text: "var i int\n" },
  ]);
});

test("parseInline splits code spans", () => {
  assert.deepEqual(parseInline("a `b` c `d"), [
    { code: false, text: "a " },
    { code: true, text: "b" },
    { code: false, text: " c `d" },
  ]);
});

test("diagnosticOffset converts a 1-based byte column", () => {
  const line = '\ts := "жук" + x';
  // Go counts bytes: each Cyrillic letter is two.
  assert.equal(diagnosticOffset(line, 1), 0);
  assert.equal(diagnosticOffset(line, 0), 0);
  assert.equal(diagnosticOffset(line, 18), line.indexOf("x"));
  assert.equal(diagnosticOffset(line, 999), line.length);
});

const key = (code: string, mods: Partial<Record<"ctrlKey" | "altKey" | "metaKey" | "shiftKey", boolean>>) => ({
  code, ctrlKey: false, altKey: false, metaKey: false, shiftKey: false, ...mods,
});

test("hotkey uses the physical key, so any layout works", () => {
  assert.equal(hotkey(key("KeyS", { ctrlKey: true })), "run");
  assert.equal(hotkey(key("KeyH", { altKey: true })), "hint");
  assert.equal(hotkey(key("KeyD", { altKey: true })), "diff");
  assert.equal(hotkey(key("KeyN", { altKey: true })), "next");
  assert.equal(hotkey(key("KeyS", {})), null);
  assert.equal(hotkey(key("KeyD", { altKey: true, ctrlKey: true })), null);
});
