-- INTEL, FLOW, GUARD and NEXUS module foundations.
INSERT INTO permissions (code, description) VALUES
 ('intel:read','View analytics and intelligence'),
 ('intel:write','Manage knowledge graph records'),
 ('flow:read','View projects, tasks and approvals'),
 ('flow:write','Manage projects, tasks and approvals'),
 ('guard:read','View risks and security findings'),
 ('guard:write','Manage risks, findings and policies'),
 ('nexus:read','View integrations and API keys'),
 ('nexus:write','Manage integrations, webhooks and API keys')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name='Admin' AND p.code IN ('intel:read','intel:write','flow:read','flow:write','guard:read','guard:write','nexus:read','nexus:write')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name='Member' AND p.code IN ('intel:read','flow:read','guard:read','nexus:read')
ON CONFLICT DO NOTHING;

CREATE TABLE intel_metrics (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL REFERENCES organizations(id),
 name text NOT NULL, value numeric NOT NULL DEFAULT 0, category text NOT NULL DEFAULT 'general',
 period text NOT NULL DEFAULT 'current', recorded_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ix_intel_metrics_org ON intel_metrics(organization_id, recorded_at DESC);

CREATE TABLE knowledge_nodes (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL REFERENCES organizations(id),
 label text NOT NULL CHECK (length(label) BETWEEN 1 AND 200), kind text NOT NULL DEFAULT 'entity',
 properties jsonb NOT NULL DEFAULT '{}', deleted_at timestamptz,
 UNIQUE (id, organization_id)
);
CREATE TABLE knowledge_edges (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL REFERENCES organizations(id),
 from_node_id uuid NOT NULL, to_node_id uuid NOT NULL, relation text NOT NULL,
 FOREIGN KEY (from_node_id, organization_id) REFERENCES knowledge_nodes(id, organization_id),
 FOREIGN KEY (to_node_id, organization_id) REFERENCES knowledge_nodes(id, organization_id)
);

CREATE TABLE projects (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL REFERENCES organizations(id),
 name text NOT NULL CHECK (length(name) BETWEEN 1 AND 200), description text NOT NULL DEFAULT '',
 status text NOT NULL DEFAULT 'active' CHECK (status IN ('draft','active','blocked','completed','archived')),
 deleted_at timestamptz, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id,name), UNIQUE (id,organization_id)
);
CREATE TABLE tasks (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL REFERENCES organizations(id),
 project_id uuid NOT NULL, title text NOT NULL CHECK (length(title) BETWEEN 1 AND 200), description text NOT NULL DEFAULT '',
 assignee_user_id uuid, status text NOT NULL DEFAULT 'todo' CHECK (status IN ('todo','in_progress','blocked','done','cancelled')),
 priority text NOT NULL DEFAULT 'medium' CHECK (priority IN ('low','medium','high','critical')),
 due_at timestamptz, deleted_at timestamptz, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY (project_id, organization_id) REFERENCES projects(id, organization_id),
 FOREIGN KEY (assignee_user_id, organization_id) REFERENCES users(id, organization_id)
);

CREATE TABLE approvals (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL REFERENCES organizations(id),
 title text NOT NULL, target_type text NOT NULL, target_id text NOT NULL,
 requester_user_id uuid NOT NULL, approver_user_id uuid,
 status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','approved','rejected','cancelled')),
 comment text NOT NULL DEFAULT '', created_at timestamptz NOT NULL DEFAULT now(), decided_at timestamptz,
 FOREIGN KEY (requester_user_id, organization_id) REFERENCES users(id, organization_id),
 FOREIGN KEY (approver_user_id, organization_id) REFERENCES users(id, organization_id)
);

CREATE TABLE risks (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL REFERENCES organizations(id),
 title text NOT NULL, description text NOT NULL DEFAULT '', severity text NOT NULL DEFAULT 'medium' CHECK (severity IN ('low','medium','high','critical')),
 status text NOT NULL DEFAULT 'open' CHECK (status IN ('open','investigating','mitigating','accepted','resolved')),
 owner_user_id uuid, deleted_at timestamptz, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY (owner_user_id, organization_id) REFERENCES users(id, organization_id)
);
CREATE TABLE security_findings (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL REFERENCES organizations(id),
 title text NOT NULL, source text NOT NULL DEFAULT 'manual', severity text NOT NULL DEFAULT 'medium' CHECK (severity IN ('low','medium','high','critical')),
 status text NOT NULL DEFAULT 'open' CHECK (status IN ('open','investigating','resolved','false_positive')),
 evidence jsonb NOT NULL DEFAULT '{}', detected_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE guard_policies (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL REFERENCES organizations(id),
 name text NOT NULL, rule text NOT NULL, enabled boolean NOT NULL DEFAULT true,
 UNIQUE (organization_id,name)
);

CREATE TABLE integrations (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL REFERENCES organizations(id),
 name text NOT NULL, provider text NOT NULL, status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','active','disabled','error')),
 config jsonb NOT NULL DEFAULT '{}', created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id,name)
);
CREATE TABLE webhooks (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL REFERENCES organizations(id),
 name text NOT NULL, target_url text NOT NULL, secret_hash text NOT NULL, events text[] NOT NULL DEFAULT '{}',
 enabled boolean NOT NULL DEFAULT true, created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id,name)
);
CREATE TABLE api_keys (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), organization_id uuid NOT NULL REFERENCES organizations(id),
 name text NOT NULL, key_prefix text NOT NULL, key_hash text NOT NULL UNIQUE, enabled boolean NOT NULL DEFAULT true,
 last_used_at timestamptz, expires_at timestamptz, created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (organization_id,name)
);
