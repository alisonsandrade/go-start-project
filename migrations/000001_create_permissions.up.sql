CREATE TABLE permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(100) NOT NULL UNIQUE,
    description VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_permissions_deleted_at ON permissions (deleted_at);

INSERT INTO permissions (code, description) VALUES
    ('user:read', 'Read a user'),
    ('user:create', 'Create a user'),
    ('user:update', 'Update a user'),
    ('user:delete', 'Delete a user'),
    ('user:list', 'List users'),
    ('role:read', 'Read a role'),
    ('role:create', 'Create a role'),
    ('role:update', 'Update a role'),
    ('role:delete', 'Delete a role'),
    ('role:assign-permissions', 'Assign permissions to a role');
