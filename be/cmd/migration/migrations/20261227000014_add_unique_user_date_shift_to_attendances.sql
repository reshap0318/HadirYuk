-- One attendance per user, date and shift. Fails without changing anything if duplicates already exist.
-- +goose Up
CREATE UNIQUE INDEX idx_user_date_shift ON attendances (user_id, date, shift_id);

-- +goose Down
DROP INDEX idx_user_date_shift ON attendances;
