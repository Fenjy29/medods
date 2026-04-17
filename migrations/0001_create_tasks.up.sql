CREATE TABLE IF NOT EXISTS tasks (
	id BIGSERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	scheduled_for DATE NULL,
	source_task_id BIGINT NULL REFERENCES tasks (id) ON DELETE CASCADE,
	recurrence_type TEXT NULL,
	recurrence_every_n_days INT NULL,
	recurrence_day_of_month INT NULL,
	recurrence_specific_dates JSONB NOT NULL DEFAULT '[]'::jsonb,
	recurrence_month_day_parity TEXT NULL,
	recurrence_starts_on DATE NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	CONSTRAINT uq_tasks_source_task_id_scheduled_for UNIQUE (source_task_id, scheduled_for),
	CONSTRAINT chk_tasks_status CHECK (status IN ('new', 'in_progress', 'done')),
	CONSTRAINT chk_tasks_recurrence_type CHECK (
		recurrence_type IS NULL OR recurrence_type IN ('daily', 'monthly', 'specific_dates', 'month_day_parity')
	),
	CONSTRAINT chk_tasks_month_parity CHECK (
		recurrence_month_day_parity IS NULL OR recurrence_month_day_parity IN ('odd', 'even')
	),
	CONSTRAINT chk_tasks_monthly_day CHECK (
		recurrence_day_of_month IS NULL OR recurrence_day_of_month BETWEEN 1 AND 30
	),
	CONSTRAINT chk_tasks_daily_interval CHECK (
		recurrence_every_n_days IS NULL OR recurrence_every_n_days > 0
	)
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks (status);
CREATE INDEX IF NOT EXISTS idx_tasks_source_task_id ON tasks (source_task_id);
CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_for ON tasks (scheduled_for);
