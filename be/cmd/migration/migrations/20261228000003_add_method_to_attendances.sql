-- How each check-in and check-out was recorded: gps, qr, manual (filled by an HR correction) or '' (unknown).
-- Existing rows are filled from what they hold: a location means GPS; a time without a location on a row
-- that HR never corrected means QR.
-- +goose Up
ALTER TABLE attendances
    ADD COLUMN method_in VARCHAR(10) NOT NULL DEFAULT '' AFTER distance_meters,
    ADD COLUMN method_out VARCHAR(10) NOT NULL DEFAULT '' AFTER image_out;

UPDATE attendances
SET method_in = CASE
        WHEN lat_in IS NOT NULL THEN 'gps'
        WHEN time_in IS NOT NULL AND corrected_at IS NULL THEN 'qr'
        ELSE ''
    END,
    method_out = CASE
        WHEN lat_out IS NOT NULL AND time_out IS NOT NULL THEN 'gps'
        WHEN time_out IS NOT NULL AND corrected_at IS NULL THEN 'qr'
        ELSE ''
    END;

-- +goose Down
ALTER TABLE attendances
    DROP COLUMN method_in,
    DROP COLUMN method_out;
