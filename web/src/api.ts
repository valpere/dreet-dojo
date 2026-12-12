// Typed client of the HTTP API (docs/hld.md §5).

export type CheckDiagnostic = {
  file: string;
  line: number;
  col: number;
  severity: "error" | "warning";
  message: string;
};

export type Card = {
  id: string;
  title: string;
  prompt_md: string;
  code: string;
  target_sec: number;
  hints_total: number;
  hints_shown: string[];
  started_at: string;
  finished: boolean;
  final_status?: "pass" | "giveup";
  grade?: number;
  srs_next_days?: number;
};

export type RunResult = {
  status: "pass" | "compile_error" | "test_fail" | "timeout";
  duration_ms: number;
  diagnostics: CheckDiagnostic[];
  raw_output: string;
  grade?: number;
  srs_next_days?: number;
};

export type Hint = { text: string; hint_index: number; hints_total: number };
export type GiveUp = { grade: number; srs_next_days: number };
export type Diff = { user_code: string; solution_code: string };
export type Stats = {
  due_today: number;
  reviewed_today: number;
  clean_compile_rate: number;
  weak_tags: { tag: string; avg_grade: number; attempts: number }[];
};

export class ApiError extends Error {
  readonly code: string;
  constructor(code: string, message: string) {
    super(message);
    this.code = code;
  }
}

// request returns null on 204.
async function request<T>(path: string, body?: object): Promise<T | null> {
  const res = await fetch(
    path,
    body && { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) },
  );
  if (res.status === 204) return null;
  const data = await res.json().catch(() => null);
  if (!res.ok || data === null) {
    throw new ApiError(data?.error?.code ?? "internal", data?.error?.message ?? `HTTP ${res.status}`);
  }
  return data as T;
}

export const api = {
  current: () => request<Card>("/api/session/current"),
  next: (ahead: boolean) => request<Card>("/api/session/next", { ahead }),
  run: (card_id: string, code: string) => request<RunResult>("/api/attempt/run", { card_id, code }),
  hint: (card_id: string) => request<Hint>("/api/attempt/hint", { card_id }),
  giveUp: (card_id: string, code: string) => request<GiveUp>("/api/attempt/giveup", { card_id, code }),
  diff: (card_id: string) => request<Diff>(`/api/attempt/diff?card_id=${encodeURIComponent(card_id)}`),
  stats: () => request<Stats>("/api/stats"),
};
