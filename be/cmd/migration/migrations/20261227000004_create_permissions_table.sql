-- +goose Up
CREATE TABLE IF NOT EXISTS permissions (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(255) NULL,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    deleted_at DATETIME(3) NULL,
    UNIQUE KEY idx_permissions_name (name),
    KEY idx_permissions_deleted_at (deleted_at)
);

-- +goose Down
DROP TABLE IF EXISTS permissions;
