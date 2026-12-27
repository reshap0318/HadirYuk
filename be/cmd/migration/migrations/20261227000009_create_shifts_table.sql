-- +goose Up
CREATE TABLE IF NOT EXISTS shifts (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    start_time VARCHAR(5) NOT NULL,
    end_time VARCHAR(5) NOT NULL,
    break_duration BIGINT NOT NULL DEFAULT 0,
    flexi_minutes BIGINT NOT NULL DEFAULT 10,
    color_code VARCHAR(7) NOT NULL,
    total_hours DECIMAL(5,2) NULL,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    deleted_at DATETIME(3) NULL,
    UNIQUE KEY idx_shifts_name (name),
    KEY idx_shifts_deleted_at (deleted_at)
);

-- +goose Down
DROP TABLE IF EXISTS shifts;
