// Pure helpers of the UI, free of DOM and CodeMirror so node can test them.

export function formatTime(seconds: number): string {
  const s = Math.max(0, Math.floor(seconds));
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
}

export type Block =
  | { kind: "p"; text: string }
  | { kind: "ul"; items: string[] }
  | { kind: "pre"; text: string };

// parseMarkdown covers what card prompts use: paragraphs, "-" lists and fences.
export function parseMarkdown(source: string): Block[] {
  const blocks: Block[] = [];
  let open: Block | null = null;
  let fence: string[] | null = null;
  for (const line of source.split("\n")) {
    if (line.startsWith("```")) {
      if (fence) blocks.push({ kind: "pre", text: fence.join("\n") });
      fence = fence ? null : [];
      open = null;
    } else if (fence) {
      fence.push(line);
    } else if (line.trim() === "") {
      open = null;
    } else if (line.startsWith("- ")) {
      if (open?.kind !== "ul") blocks.push((open = { kind: "ul", items: [] }));
      open.items.push(line.slice(2));
    } else if (open?.kind === "p") {
      open.text += ` ${line.trim()}`;
    } else if (open?.kind === "ul") {
      open.items[open.items.length - 1] += ` ${line.trim()}`;
    } else {
      blocks.push((open = { kind: "p", text: line.trim() }));
    }
  }
  if (fence) blocks.push({ kind: "pre", text: fence.join("\n") });
  return blocks;
}

export type Span = { code: boolean; text: string };

export function parseInline(text: string): Span[] {
  const parts = text.split("`");
  // An unpaired backtick stays literal.
  if (parts.length % 2 === 0) parts.push(`${parts.splice(-2).join("`")}`);
  return parts.map((part, i) => ({ code: i % 2 === 1, text: part })).filter((s) => s.text !== "");
}

// diagnosticOffset turns Go's 1-based byte column into a UTF-16 offset in line.
export function diagnosticOffset(line: string, col: number): number {
  const encoder = new TextEncoder();
  let bytes = 0;
  let offset = 0;
  for (const char of line) {
    if (bytes >= col - 1) break;
    bytes += encoder.encode(char).length;
    offset += char.length;
  }
  return offset;
}

export type Action = "run" | "hint" | "diff" | "next";

type Key = { code: string; ctrlKey: boolean; altKey: boolean; metaKey: boolean; shiftKey: boolean };

// hotkey matches physical keys, so the shortcuts work with any keyboard layout.
export function hotkey(e: Key): Action | null {
  if (e.metaKey || e.shiftKey || e.ctrlKey === e.altKey) return null;
  if (e.ctrlKey) return e.code === "KeyS" ? "run" : null;
  return ({ KeyH: "hint", KeyD: "diff", KeyN: "next" } as const)[e.code as "KeyH"] ?? null;
}
