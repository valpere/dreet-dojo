// Scenario for cdp-run.mjs against a stack with an empty history: the first card
// (go-01) is typed into, broken, solved from the deck, diffed and left behind.
// Exits non-zero on the first failed expectation. Never prints the solution.
import { readFileSync } from "node:fs";

const card = new URL("../decks/go-drills-01/go-01-filter-inplace/", import.meta.url);

export default async ({ evaluate, waitFor, type, key, problems }) => {
  const expect = (ok, what) => {
    if (!ok) throw new Error(`failed: ${what}`);
    console.log("ok:", what);
  };
  const count = (selector) => evaluate(`document.querySelectorAll(${JSON.stringify(selector)}).length`);
  const lines = () => evaluate(`[...document.querySelectorAll(".cm-content .cm-line")].map((l) => l.textContent).join("\\n")`);
  // Replace the whole editor content the way a user's paste would.
  const paste = (code) => evaluate(`(() => {
    const el = document.querySelector(".cm-content");
    el.focus();
    document.execCommand("selectAll");
    const data = new DataTransfer();
    data.setData("text/plain", ${JSON.stringify(code)});
    el.dispatchEvent(new ClipboardEvent("paste", { clipboardData: data, bubbles: true, cancelable: true }));
  })()`);
  const check = async (code, verdict) => {
    await paste(code);
    await evaluate(`document.getElementById("status").textContent = ""`);
    await key("KeyS", 83, 2);
    await waitFor(`${verdict}.test(document.getElementById("status").textContent)`);
    console.log("ok: Ctrl+S gives", String(verdict));
  };

  await waitFor(`!!document.querySelector(".cm-content") && document.getElementById("title").textContent !== ""`);
  const title = () => evaluate(`document.getElementById("title").textContent`);
  const first = await title();

  await evaluate(`document.querySelector(".cm-content").focus()`);
  await key("KeyA", 65, 2);
  await type("package kata\nfunc f() {\nfmt.");
  await new Promise((r) => setTimeout(r, 1500));
  expect((await lines()) === "package kata\nfunc f() {\n\tfmt.", "auto-indent only, nothing is closed or completed");
  expect((await count(".cm-tooltip")) === 0, "no popups");

  const stub = readFileSync(new URL("kata.go", card), "utf8");
  await check(stub, /не пройдено/);
  await check(stub + "\nvar _ = undefinedThing\n", /компіляції/);
  expect((await count(".cm-lint-marker-error")) === 1, "one lint marker");
  await check(readFileSync(new URL("solution.go", card), "utf8"), /Пройдено/);
  await key("KeyD", 68, 1);
  await waitFor(`!!document.querySelector(".cm-mergeView")`);
  expect((await count(".cm-mergeView .cm-editor")) === 2, "Alt+D opens both sides");
  await key("KeyN", 78, 1);
  await waitFor(`document.getElementById("merge").hidden && document.getElementById("title").textContent !== ${JSON.stringify(first)}`);
  expect(true, `Alt+N moves on to "${await title()}"`);
  expect(problems.length === 0, `no console errors ${JSON.stringify(problems)}`);
};
