CREATE TABLE IF NOT EXISTS notifications (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    loan_id BIGINT REFERENCES loans(id) ON DELETE CASCADE,
    type TEXT NOT NULL CHECK (type IN (
        'loan_borrowed',
        'loan_due_soon',
        'loan_overdue',
        'loan_returned',
        'loan_returned_fine'
    )),
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    read_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS notifications_user_idx ON notifications(user_id, created_at DESC);

CREATE UNIQUE INDEX IF NOT EXISTS notifications_loan_type_uidx
    ON notifications(loan_id, type)
    WHERE loan_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS loans_active_due_idx
    ON loans(due_at)
    WHERE returned_at IS NULL;
