import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { test } from "node:test";

const here = new URL(".", import.meta.url);

test("no assisting editor extension is imported", () => {
  const banned = /basicSetup|minimalSetup|autocompletion|completionKeymap|closeBrackets|snippet|@codemirror\/autocomplete|from "codemirror"/;
  for (const name of readdirSync(here)) {
    if (!name.endsWith(".ts") || name.endsWith(".test.ts")) continue;
    assert.doesNotMatch(readFileSync(new URL(name, here), "utf8"), banned, name);
  }
});

test("direct dependencies are limited to vite, typescript and @codemirror/*", () => {
  const pkg = JSON.parse(readFileSync(new URL("../package.json", here), "utf8"));
  for (const dep of Object.keys({ ...pkg.dependencies, ...pkg.devDependencies })) {
    assert.match(dep, /^(vite|typescript|@codemirror\/(?!autocomplete).+)$/);
  }
});
