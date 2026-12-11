-- Phase 2 core entities and permissions.
INSERT INTO permissions (code, description) VALUES
 ('department:delete','Delete departments'),
 ('employee:delete','Delete employees'),
 ('team:read','View teams'),
 ('team:write','Create and manage teams'),
 ('invitation:manage','Create and manage invitations'),
 ('notification:read','View notifications')
ON CONFLICT (code) DO NOTHING;

CREATE TABLE teams (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations(id),
    name            text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    deleted_at      timestamptz,
    UNIQUE (organization_id, name),
    UNIQUE (id, organization_id)
);

CREATE TABLE team_members (
    team_id         uuid NOT NULL,
    user_id         uuid NOT NULL,
    organization_id uuid NOT NULL,
    joined_at       timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (team_id, user_id),
    FOREIGN KEY (team_id, organization_id) REFERENCES teams(id, organization_id) ON DELETE CASCADE,
    FOREIGN KEY (user_id, organization_id) REFERENCES users(id, organization_id) ON DELETE CASCADE
);

CREATE TABLE invitations (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations(id),
    email           text NOT NULL,
    role_name       text NOT NULL,
    token_hash      text NOT NULL,
    status          text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','accepted','revoked','expired')),
    expires_at      timestamptz NOT NULL,
    accepted_at     timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, email, status)
);

CREATE TABLE notifications (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations(id),
    user_id         uuid NOT NULL,
    title           text NOT NULL,
    body            text NOT NULL DEFAULT '',
    read_at         timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (user_id, organization_id) REFERENCES users(id, organization_id) ON DELETE CASCADE
);
CREATE INDEX ix_notifications_user ON notifications(organization_id, user_id, created_at DESC);

-- Existing organizations receive the Phase 2 permissions appropriate to their default roles.
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.code = ANY(CASE r.name WHEN 'Admin' THEN ARRAY['department:delete','employee:delete','team:read','team:write','invitation:manage','notification:read'] ELSE ARRAY['team:read','notification:read'] END)
ON CONFLICT DO NOTHING;
