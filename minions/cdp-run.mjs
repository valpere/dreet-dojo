#!/usr/bin/env node
// Usage: cdp-run.mjs <url> <scenario.mjs>
// Starts a throwaway headless chromium, opens url and calls the scenario's
// default export with { evaluate, waitFor, type, key, click, shot, problems }.
import { spawn } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { join, resolve } from "node:path";
import { setTimeout as sleep } from "node:timers/promises";

const [url, scenario] = process.argv.slice(2);
if (!scenario) throw new Error("usage: cdp-run.mjs <url> <scenario.mjs>");

// snap chromium cannot write outside its own directory.
const profile = mkdtempSync(join(homedir(), "snap/chromium/common/cdp-run-"));
const chromium = spawn("chromium", ["--headless=new", "--remote-debugging-port=0", `--user-data-dir=${profile}`, "about:blank"], { stdio: "ignore" });
let ws;
try {
  let port;
  for (let i = 0; i < 100 && !port; i++) {
    await sleep(100);
    try { port = readFileSync(join(profile, "DevToolsActivePort"), "utf8").split("\n")[0]; } catch {}
  }
  if (!port) throw new Error("chromium did not open a debugging port");
  const pages = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
  ws = new WebSocket(pages.find((p) => p.type === "page").webSocketDebuggerUrl);
  await new Promise((ok, fail) => { ws.onopen = ok; ws.onerror = fail; });

  let id = 0;
  const pending = new Map();
  const problems = [];
  ws.onmessage = ({ data }) => {
    const m = JSON.parse(data);
    if (m.id) {
      const [ok, fail] = pending.get(m.id);
      pending.delete(m.id);
      return m.error ? fail(new Error(m.error.message)) : ok(m.result);
    }
    if (m.method === "Runtime.exceptionThrown") problems.push(m.params.exceptionDetails.text);
    if (m.method === "Log.entryAdded" && m.params.entry.level === "error") problems.push(`${m.params.entry.text} ${m.params.entry.url ?? ""}`);
  };
  const send = (method, params = {}) => new Promise((ok, fail) => {
    pending.set(++id, [ok, fail]);
    ws.send(JSON.stringify({ id, method, params }));
  });
  const evaluate = async (expression) => {
    const r = await send("Runtime.evaluate", { expression, returnByValue: true, awaitPromise: true });
    if (r.exceptionDetails) throw new Error(r.exceptionDetails.exception?.description ?? r.exceptionDetails.text);
    return r.result.value;
  };
  const waitFor = async (expression, ms = 30000) => {
    for (const end = Date.now() + ms; Date.now() < end; await sleep(100)) {
      if (await evaluate(expression)) return;
    }
    throw new Error(`timeout: ${expression}`);
  };
  // type inserts text character by character, as a keyboard would.
  const type = async (text) => {
    for (const ch of text) {
      if (ch === "\n") await key("Enter", 13);
      else {
        await send("Input.dispatchKeyEvent", { type: "keyDown", text: ch, key: ch });
        await send("Input.dispatchKeyEvent", { type: "keyUp", key: ch });
      }
    }
  };
  // modifiers: 1 Alt, 2 Ctrl.
  const key = async (code, keyCode, modifiers = 0) => {
    const name = code.replace(/^Key/, "").toLowerCase();
    const event = { code, key: code.startsWith("Key") ? name : code, windowsVirtualKeyCode: keyCode, modifiers };
    await send("Input.dispatchKeyEvent", { type: "keyDown", ...event, ...(code === "Enter" && { text: "\r" }) });
    await send("Input.dispatchKeyEvent", { type: "keyUp", ...event });
  };
  const click = (selector) => evaluate(`document.querySelector(${JSON.stringify(selector)}).click()`);
  const shot = async (file) => writeFileSync(file, Buffer.from((await send("Page.captureScreenshot")).data, "base64"));

  await send("Runtime.enable");
  await send("Log.enable");
  await send("Page.enable");
  await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 800, deviceScaleFactor: 1, mobile: false });
  await send("Page.navigate", { url });
  await (await import(resolve(scenario))).default({ evaluate, waitFor, type, key, click, shot, problems });
} finally {
  ws?.close();
  chromium.kill();
  await new Promise((ok) => chromium.once("exit", ok));
  rmSync(profile, { recursive: true, force: true });
}
