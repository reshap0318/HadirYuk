-- +goose Up
CREATE TABLE IF NOT EXISTS qr_codes (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    office_id BIGINT UNSIGNED NOT NULL,
    code_value VARCHAR(255) NOT NULL,
    signature VARCHAR(255) NOT NULL,
    expires_at DATETIME(3) NOT NULL,
    is_active TINYINT(1) NOT NULL DEFAULT 1,
    created_by BIGINT UNSIGNED NOT NULL,
    revoked_at DATETIME(3) NULL,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    deleted_at DATETIME(3) NULL,
    UNIQUE KEY idx_qr_codes_code_value (code_value),
    KEY idx_qr_codes_office_id (office_id),
    KEY idx_qr_codes_created_by (created_by),
    KEY idx_qr_codes_deleted_at (deleted_at),
    CONSTRAINT fk_qr_codes_creator FOREIGN KEY (created_by) REFERENCES users (id),
    CONSTRAINT fk_qr_codes_office FOREIGN KEY (office_id) REFERENCES office_locations (id)
);

-- +goose Down
DROP TABLE IF EXISTS qr_codes;
