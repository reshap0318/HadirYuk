-- +goose Up
CREATE TABLE IF NOT EXISTS user_profiles (
    user_id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    department VARCHAR(100) NULL,
    position VARCHAR(100) NULL,
    phone VARCHAR(20) NULL,
    join_date DATETIME(3) NULL,
    face_photo_url VARCHAR(500) NULL,
    face_embedding TEXT NULL,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    CONSTRAINT fk_users_profile FOREIGN KEY (user_id) REFERENCES users (id)
);

-- +goose Down
DROP TABLE IF EXISTS user_profiles;
