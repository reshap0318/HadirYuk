-- One row per HR correction, with the values before and after. The app only inserts and reads.
-- +goose Up
CREATE TABLE IF NOT EXISTS attendance_corrections (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    attendance_id BIGINT UNSIGNED NOT NULL,
    corrected_by BIGINT UNSIGNED NOT NULL,
    reason TEXT NOT NULL,
    created_at DATETIME(3) NOT NULL,
    old_time_in DATETIME(3) NULL,
    old_time_out DATETIME(3) NULL,
    old_status VARCHAR(20) NOT NULL,
    old_status_out VARCHAR(20) NOT NULL DEFAULT '',
    old_duration_minutes BIGINT NOT NULL DEFAULT 0,
    old_overtime_minutes BIGINT NOT NULL DEFAULT 0,
    new_time_in DATETIME(3) NULL,
    new_time_out DATETIME(3) NULL,
    new_status VARCHAR(20) NOT NULL,
    new_status_out VARCHAR(20) NOT NULL DEFAULT '',
    new_duration_minutes BIGINT NOT NULL DEFAULT 0,
    new_overtime_minutes BIGINT NOT NULL DEFAULT 0,
    KEY idx_attendance_corrections_attendance_id (attendance_id),
    CONSTRAINT fk_attendance_corrections_attendance FOREIGN KEY (attendance_id) REFERENCES attendances (id),
    CONSTRAINT fk_attendance_corrections_user FOREIGN KEY (corrected_by) REFERENCES users (id)
);

-- +goose Down
DROP TABLE IF EXISTS attendance_corrections;
