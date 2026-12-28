-- Usernames keep the capitalization typed, and are unique ignoring ASCII case.
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username_lower ON users(LOWER(username));
