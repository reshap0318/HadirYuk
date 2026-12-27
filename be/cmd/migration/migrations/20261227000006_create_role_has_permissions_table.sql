-- +goose Up
CREATE TABLE IF NOT EXISTS role_has_permissions (
    role_id BIGINT UNSIGNED NOT NULL,
    permission_id BIGINT UNSIGNED NOT NULL,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    PRIMARY KEY (role_id, permission_id),
    CONSTRAINT fk_role_has_permissions_permission FOREIGN KEY (permission_id) REFERENCES permissions (id),
    CONSTRAINT fk_role_has_permissions_role FOREIGN KEY (role_id) REFERENCES roles (id)
);

-- +goose Down
DROP TABLE IF EXISTS role_has_permissions;
