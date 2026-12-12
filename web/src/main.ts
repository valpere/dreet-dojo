// The page controller. The server owns the attempt; this only mirrors it.
import { api, ApiError, type Card, type RunResult, type Stats } from "./api.ts";
import { Editor, review } from "./editor.ts";
import { formatTime, hotkey, parseInline, parseMarkdown, type Action } from "./logic.ts";
import "./style.css";

const $ = <T extends HTMLElement = HTMLElement>(id: string) => document.getElementById(id) as T;

const editor = new Editor($("editor"));
let card: Card | null = null;
let merge: ReturnType<typeof review> | null = null;
let busy = false;

function el(tag: string, text = "", className = ""): HTMLElement {
  const node = document.createElement(tag);
  node.textContent = text;
  node.className = className;
  return node;
}

function inline(tag: string, text: string): HTMLElement {
  const node = el(tag);
  node.append(...parseInline(text).map((s) => (s.code ? el("code", s.text) : document.createTextNode(s.text))));
  return node;
}

function renderPrompt(markdown: string): void {
  $("prompt").replaceChildren(
    ...parseMarkdown(markdown).map((block) => {
      if (block.kind === "pre") return el("pre", block.text);
      if (block.kind === "p") return inline("p", block.text);
      const list = el("ul");
      list.append(...block.items.map((item) => inline("li", item)));
      return list;
    }),
  );
}

function say(message: string, kind: "" | "ok" | "bad" = "", output = ""): void {
  $("status").textContent = message;
  $("status").className = kind;
  $("output").textContent = output;
}

function closeReview(): void {
  merge?.destroy();
  merge = null;
  $("merge").hidden = true;
  $("editor").hidden = false;
}

function refresh(): void {
  const active = card !== null && !card.finished;
  $<HTMLButtonElement>("run").disabled = busy || !active;
  $<HTMLButtonElement>("giveup").disabled = busy || !active;
  $<HTMLButtonElement>("hint").disabled = busy || !active || card!.hints_shown.length >= card!.hints_total;
  $<HTMLButtonElement>("diff").disabled = busy || !card?.finished;
  $<HTMLButtonElement>("next").disabled = busy || active;
  $("hint-count").textContent = card ? `${card.hints_shown.length}/${card.hints_total}` : "";
}

function tick(): void {
  const timer = $("timer");
  if (!card || card.finished) return;
  const elapsed = (Date.now() - Date.parse(card.started_at)) / 1000;
  timer.textContent = `${formatTime(elapsed)} / ${formatTime(card.target_sec)}`;
  timer.className = elapsed > card.target_sec ? "bad" : "";
}

function disarmGiveUp(): void {
  const button = $("giveup");
  button.classList.remove("armed");
  button.textContent = "Здатися";
}

function show(next: Card): void {
  card = next;
  closeReview();
  disarmGiveUp();
  $("empty").hidden = true;
  $("workspace").hidden = false;
  $("title").textContent = next.title;
  $("timer").textContent = "";
  renderPrompt(next.prompt_md);
  $("hints").replaceChildren(...next.hints_shown.map((h) => inline("li", h)));
  editor.load(next.code, next.finished);
  if (next.finished) {
    closed(next.final_status === "pass", next.grade!, next.srs_next_days!);
  } else {
    say("Ctrl+S — перевірити");
  }
  tick();
  editor.focus();
}

// closed reports a finished attempt.
function closed(passed: boolean, grade: number, days: number, output = ""): void {
  const result = passed ? "Пройдено" : "Здано";
  say(`${result}. Оцінка ${grade}, повторення через ${days} дн. Alt+D — еталон, Alt+N — далі.`, passed ? "ok" : "bad", output);
}

function renderStats(stats: Stats): void {
  const rows: [string, string][] = [
    ["У черзі сьогодні", String(stats.due_today)],
    ["Опрацьовано сьогодні", String(stats.reviewed_today)],
    ["Без помилок компіляції (30 днів)", `${Math.round(stats.clean_compile_rate * 100)}%`],
    ...stats.weak_tags.map((t): [string, string] => [`Слабкий тег: ${t.tag}`, `${t.avg_grade.toFixed(1)} (${t.attempts})`]),
  ];
  $("stats-list").replaceChildren(...rows.flatMap(([name, value]) => [el("dt", name), el("dd", value)]));
}

async function showStats(): Promise<void> {
  renderStats((await api.stats())!);
  $<HTMLDialogElement>("stats-dialog").showModal();
}

// showEmpty is the state with nothing due (UC-01 5a).
async function showEmpty(): Promise<void> {
  card = null;
  closeReview();
  $("workspace").hidden = true;
  $("empty").hidden = false;
  $("title").textContent = "";
  $("timer").textContent = "";
  await showStats();
}

async function take(ahead: boolean): Promise<void> {
  const next = await api.next(ahead);
  if (next) show(next);
  else await showEmpty();
}

async function start(): Promise<void> {
  const current = await api.current();
  if (current) show(current);
  else await take(false);
}

function report(result: RunResult): void {
  editor.mark(result.diagnostics);
  const output = [
    ...result.diagnostics.map((d) => `${d.file}:${d.line}:${d.col}: ${d.message}`),
    result.raw_output,
  ].join("\n");
  if (result.status === "pass") {
    card!.finished = true;
    editor.lock();
    closed(true, result.grade!, result.srs_next_days!, output);
    return;
  }
  const names = { compile_error: "Помилка компіляції", test_fail: "Тести не пройдено", timeout: "Перевищено час" };
  say(`${names[result.status]} (${result.duration_ms} мс)`, "bad", output);
}

const actions: Record<Action | "giveup", () => Promise<void>> = {
  async run() {
    if (!card || card.finished) return;
    say("Перевіряю…");
    report((await api.run(card.id, editor.code()))!);
  },
  async hint() {
    if (!card || card.finished || card.hints_shown.length >= card.hints_total) return;
    const hint = (await api.hint(card.id))!;
    card.hints_shown.push(hint.text);
    $("hints").append(inline("li", hint.text));
  },
  async diff() {
    if (!card) return;
    if (merge) return closeReview();
    if (!card.finished) return say("Еталон відкриється після проходження або здачі.");
    const diff = (await api.diff(card.id))!;
    $("editor").hidden = true;
    $("merge").hidden = false;
    merge = review($("merge"), diff.user_code, diff.solution_code);
  },
  async next() {
    if (card && !card.finished) return say("Спершу пройдіть картку або здайтеся.");
    await take(false);
  },
  async giveup() {
    if (!card || card.finished) return;
    const button = $("giveup");
    // Two clicks: giving up cannot be undone.
    if (!button.classList.contains("armed")) {
      button.classList.add("armed");
      button.textContent = "Точно здатися?";
      return;
    }
    const out = (await api.giveUp(card.id, editor.code()))!;
    card.finished = true;
    editor.lock();
    closed(false, out.grade, out.srs_next_days);
  },
};

// perform runs one action at a time and reports failures.
async function perform(work: () => Promise<void>): Promise<void> {
  if (busy) return;
  busy = true;
  refresh();
  try {
    await work();
  } catch (error) {
    // The server restarted or another tab moved on: take its state.
    if (error instanceof ApiError && error.code === "no_active_attempt") {
      await start().then(() => say("Стан оновлено з сервера."), (e) => say(String(e), "bad"));
    } else {
      say(error instanceof Error ? error.message : String(error), "bad");
    }
  } finally {
    busy = false;
    refresh();
  }
}

for (const name of ["run", "hint", "diff", "next", "giveup"] as const) {
  $(name).addEventListener("click", () => {
    if (name !== "giveup") disarmGiveUp();
    void perform(actions[name]);
  });
}
$("stats").addEventListener("click", () => void perform(showStats));
$("ahead").addEventListener("click", () => void perform(() => take(true)));
window.addEventListener(
  "keydown",
  (e) => {
    const action = hotkey(e);
    if (!action) return;
    e.preventDefault();
    e.stopPropagation();
    disarmGiveUp();
    if (!e.repeat) void perform(actions[action]);
  },
  { capture: true },
);
setInterval(tick, 500);
void perform(start);
