-- +goose Up
CREATE TABLE IF NOT EXISTS user_shift_assignments (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    shift_id BIGINT UNSIGNED NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NULL,
    is_active TINYINT(1) NOT NULL DEFAULT 1,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    deleted_at DATETIME(3) NULL,
    KEY idx_user_shift_assignments_user_id (user_id),
    KEY idx_user_shift_assignments_shift_id (shift_id),
    KEY idx_user_shift_assignments_deleted_at (deleted_at),
    CONSTRAINT fk_user_shift_assignments_shift FOREIGN KEY (shift_id) REFERENCES shifts (id),
    CONSTRAINT fk_user_shift_assignments_user FOREIGN KEY (user_id) REFERENCES users (id)
);

-- +goose Down
DROP TABLE IF EXISTS user_shift_assignments;
