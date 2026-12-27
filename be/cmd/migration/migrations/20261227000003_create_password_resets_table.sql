-- +goose Up
CREATE TABLE IF NOT EXISTS password_resets (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    email VARCHAR(255) NOT NULL,
    token VARCHAR(255) NOT NULL,
    expires_at DATETIME(3) NOT NULL,
    used TINYINT(1) NULL DEFAULT 0,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    deleted_at DATETIME(3) NULL,
    UNIQUE KEY idx_password_resets_token (token),
    KEY idx_password_resets_email (email),
    KEY idx_password_resets_deleted_at (deleted_at)
);

-- +goose Down
DROP TABLE IF EXISTS password_resets;
