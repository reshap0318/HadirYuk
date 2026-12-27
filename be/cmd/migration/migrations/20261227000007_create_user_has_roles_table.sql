-- +goose Up
CREATE TABLE IF NOT EXISTS user_has_roles (
    user_id BIGINT UNSIGNED NOT NULL,
    role_id BIGINT UNSIGNED NOT NULL,
    created_at DATETIME(3) NULL,
    PRIMARY KEY (user_id, role_id),
    CONSTRAINT fk_user_has_roles_role FOREIGN KEY (role_id) REFERENCES roles (id)
);

-- +goose Down
DROP TABLE IF EXISTS user_has_roles;
