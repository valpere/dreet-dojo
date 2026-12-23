CREATE TABLE IF NOT EXISTS card_state (
    card_id          TEXT PRIMARY KEY,
    deck_id          TEXT    NOT NULL,
    prereq_card_id   TEXT,
    sort_order       INTEGER NOT NULL DEFAULT 0,
    tags_json        TEXT    NOT NULL DEFAULT '[]',
    reps             INTEGER NOT NULL DEFAULT 0,   -- серія успішних повторень підряд
    lapses           INTEGER NOT NULL DEFAULT 0,
    interval_days    REAL    NOT NULL DEFAULT 0.0,
    ease_factor      REAL    NOT NULL DEFAULT 2.5,
    due_at           INTEGER NOT NULL DEFAULT 0,   -- 0 = нова картка
    active           INTEGER NOT NULL DEFAULT 1,   -- 0 = картки вже немає на диску
    last_reviewed_at INTEGER
);
CREATE INDEX IF NOT EXISTS idx_card_state_due ON card_state (due_at, sort_order);

CREATE TABLE IF NOT EXISTS attempts (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    card_id        TEXT    NOT NULL,
    started_at     INTEGER NOT NULL,
    finished_at    INTEGER NOT NULL,
    elapsed_sec    INTEGER NOT NULL,
    target_sec     INTEGER NOT NULL,
    compile_errors INTEGER NOT NULL DEFAULT 0,
    test_fails     INTEGER NOT NULL DEFAULT 0,
    hints_used     INTEGER NOT NULL DEFAULT 0,
    status         TEXT    NOT NULL CHECK (status IN ('pass', 'giveup')),
    grade          INTEGER NOT NULL CHECK (grade BETWEEN 1 AND 4),
    FOREIGN KEY (card_id) REFERENCES card_state(card_id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_attempts_card_time ON attempts (card_id, finished_at DESC);
