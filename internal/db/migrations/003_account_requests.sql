CREATE TABLE IF NOT EXISTS account_requests (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL COLLATE NOCASE,
    password_hash TEXT NOT NULL,
    requested_role TEXT NOT NULL CHECK (requested_role IN ('admin', 'user')),
    assigned_role TEXT CHECK (assigned_role IS NULL OR assigned_role IN ('admin', 'user')),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'denied')),
    reviewed_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_account_requests_status ON account_requests(status, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_account_requests_pending_username
    ON account_requests(username) WHERE status = 'pending';
