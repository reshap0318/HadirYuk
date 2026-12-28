-- Keep the shift hours with each attendance, so that editing a shift does not change past days.
-- Existing rows get the current hours of their shift; no other value changes.
-- +goose Up
ALTER TABLE attendances
    ADD COLUMN shift_start VARCHAR(5) NOT NULL DEFAULT '' AFTER shift_id,
    ADD COLUMN shift_end VARCHAR(5) NOT NULL DEFAULT '' AFTER shift_start;

UPDATE attendances a
JOIN shifts s ON s.id = a.shift_id
SET a.shift_start = s.start_time, a.shift_end = s.end_time;

-- +goose Down
ALTER TABLE attendances
    DROP COLUMN shift_start,
    DROP COLUMN shift_end;
