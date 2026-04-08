-- Task recurrence settings (one-to-one with a task)
CREATE TABLE IF NOT EXISTS task_recurrences (
    id           BIGSERIAL PRIMARY KEY,
    task_id      BIGINT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    type         TEXT NOT NULL,
    start_date   DATE NOT NULL,
    end_date     DATE NOT NULL,
    interval_days INT NOT NULL DEFAULT 0,
    month_days   INT[] NOT NULL DEFAULT '{}',
    dates        DATE[] NOT NULL DEFAULT '{}',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT task_recurrences_task_id_unique UNIQUE (task_id),
    CONSTRAINT task_recurrences_end_after_start CHECK (end_date > start_date)
);

-- Pre-computed occurrence instances generated from a recurrence rule
CREATE TABLE IF NOT EXISTS task_occurrences (
    id             BIGSERIAL PRIMARY KEY,
    task_id        BIGINT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    recurrence_id  BIGINT NOT NULL REFERENCES task_recurrences(id) ON DELETE CASCADE,
    scheduled_date DATE NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_task_occurrences_task_id        ON task_occurrences (task_id);
CREATE INDEX IF NOT EXISTS idx_task_occurrences_scheduled_date ON task_occurrences (scheduled_date);
