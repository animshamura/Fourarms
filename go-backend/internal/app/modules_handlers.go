package app

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/lib/pq"
)

// INTEL

type intelMetric struct {
	ID, Name, Category, Period string
	Value                      float64
	RecordedAt                 time.Time `json:"recorded_at"`
}
type knowledgeNode struct {
	ID, Label, Kind string
	Properties      any
}

func (s *Server) handleIntelSummary(w http.ResponseWriter, r *http.Request, p *Principal) {
	var departments, employees, projects, openRisks, integrations int
	_ = s.db.QueryRowContext(r.Context(), `SELECT count(*) FROM departments WHERE organization_id=$1 AND deleted_at IS NULL`, p.OrgID).Scan(&departments)
	_ = s.db.QueryRowContext(r.Context(), `SELECT count(*) FROM employees WHERE organization_id=$1 AND deleted_at IS NULL`, p.OrgID).Scan(&employees)
	_ = s.db.QueryRowContext(r.Context(), `SELECT count(*) FROM projects WHERE organization_id=$1 AND deleted_at IS NULL`, p.OrgID).Scan(&projects)
	_ = s.db.QueryRowContext(r.Context(), `SELECT count(*) FROM risks WHERE organization_id=$1 AND deleted_at IS NULL AND status IN ('open','investigating','mitigating')`, p.OrgID).Scan(&openRisks)
	_ = s.db.QueryRowContext(r.Context(), `SELECT count(*) FROM integrations WHERE organization_id=$1 AND status='active'`, p.OrgID).Scan(&integrations)
	writeJSON(w, http.StatusOK, map[string]int{"departments": departments, "employees": employees, "projects": projects, "open_risks": openRisks, "active_integrations": integrations})
}

func (s *Server) handleIntelMetrics(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,name,value,category,period,recorded_at FROM intel_metrics WHERE organization_id=$1 ORDER BY recorded_at DESC LIMIT 200`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	out := make([]intelMetric, 0)
	for rows.Next() {
		var m intelMetric
		if err := rows.Scan(&m.ID, &m.Name, &m.Value, &m.Category, &m.Period, &m.RecordedAt); err != nil {
			s.internal(w, r, err)
			return
		}
		out = append(out, m)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateMetric(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct {
		Name     string  `json:"name"`
		Value    float64 `json:"value"`
		Category string  `json:"category"`
		Period   string  `json:"period"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Name == "" {
		writeError(w, 422, "invalid name")
		return
	}
	if in.Category == "" {
		in.Category = "general"
	}
	if in.Period == "" {
		in.Period = "current"
	}
	var m intelMetric
	err := s.db.QueryRowContext(r.Context(), `INSERT INTO intel_metrics(organization_id,name,value,category,period) VALUES($1,$2,$3,$4,$5) RETURNING id,name,value,category,period,recorded_at`, p.OrgID, in.Name, in.Value, in.Category, in.Period).Scan(&m.ID, &m.Name, &m.Value, &m.Category, &m.Period, &m.RecordedAt)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (s *Server) handleKnowledgeNodes(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,label,kind,properties FROM knowledge_nodes WHERE organization_id=$1 AND deleted_at IS NULL ORDER BY label`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	out := make([]knowledgeNode, 0)
	for rows.Next() {
		var n knowledgeNode
		var raw []byte
		if err := rows.Scan(&n.ID, &n.Label, &n.Kind, &raw); err != nil {
			s.internal(w, r, err)
			return
		}
		_ = json.Unmarshal(raw, &n.Properties)
		out = append(out, n)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateKnowledgeNode(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in knowledgeNode
	if !decode(w, r, &in) {
		return
	}
	if in.Label == "" {
		writeError(w, 422, "invalid label")
		return
	}
	if in.Kind == "" {
		in.Kind = "entity"
	}
	raw, _ := json.Marshal(in.Properties)
	if in.Properties == nil {
		raw = []byte("{}")
	}
	var n knowledgeNode
	if err := s.db.QueryRowContext(r.Context(), `INSERT INTO knowledge_nodes(organization_id,label,kind,properties) VALUES($1,$2,$3,$4::jsonb) RETURNING id,label,kind,properties`, p.OrgID, in.Label, in.Kind, string(raw)).Scan(&n.ID, &n.Label, &n.Kind, &raw); err != nil {
		s.internal(w, r, err)
		return
	}
	_ = json.Unmarshal(raw, &n.Properties)
	writeJSON(w, http.StatusCreated, n)
}

// FLOW

type project struct {
	ID, Name, Description, Status string `json:"-"`
}

func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,name,description,status FROM projects WHERE organization_id=$1 AND deleted_at IS NULL ORDER BY created_at DESC`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	type outProject struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Status      string `json:"status"`
	}
	out := make([]outProject, 0)
	for rows.Next() {
		var v outProject
		if err := rows.Scan(&v.ID, &v.Name, &v.Description, &v.Status); err != nil {
			s.internal(w, r, err)
			return
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct{ Name, Description, Status string }
	if !decode(w, r, &in) {
		return
	}
	if in.Name == "" {
		writeError(w, 422, "invalid name")
		return
	}
	if in.Status == "" {
		in.Status = "active"
	}
	var id, name, description, status string
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	if err := tx.QueryRowContext(r.Context(), `INSERT INTO projects(organization_id,name,description,status) VALUES($1,$2,$3,$4) RETURNING id,name,description,status`, p.OrgID, in.Name, in.Description, in.Status).Scan(&id, &name, &description, &status); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := audit(r.Context(), tx, p.OrgID, p.UserID, "flow.project_created", "project", id, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "name": name, "description": description, "status": status})
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,project_id,title,description,coalesce(assignee_user_id::text,''),status,priority,coalesce(due_at::text,'') FROM tasks WHERE organization_id=$1 AND deleted_at IS NULL ORDER BY created_at DESC`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	type taskOut struct {
		ID, ProjectID, Title, Description, AssigneeID, Status, Priority, DueAt string `json:"-"`
	}
	type taskJSON struct {
		ID          string `json:"id"`
		ProjectID   string `json:"project_id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		AssigneeID  string `json:"assignee_user_id"`
		Status      string `json:"status"`
		Priority    string `json:"priority"`
		DueAt       string `json:"due_at"`
	}
	out := make([]taskJSON, 0)
	for rows.Next() {
		var v taskOut
		if err := rows.Scan(&v.ID, &v.ProjectID, &v.Title, &v.Description, &v.AssigneeID, &v.Status, &v.Priority, &v.DueAt); err != nil {
			s.internal(w, r, err)
			return
		}
		out = append(out, taskJSON{v.ID, v.ProjectID, v.Title, v.Description, v.AssigneeID, v.Status, v.Priority, v.DueAt})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct{ ProjectID, Title, Description, AssigneeID, Status, Priority, DueAt string }
	if !decode(w, r, &in) {
		return
	}
	if in.Title == "" || in.ProjectID == "" {
		writeError(w, 422, "invalid input")
		return
	}
	if in.Status == "" {
		in.Status = "todo"
	}
	if in.Priority == "" {
		in.Priority = "medium"
	}
	var assignee any
	if in.AssigneeID != "" {
		assignee = in.AssigneeID
	}
	var due any
	if in.DueAt != "" {
		due = in.DueAt
	}
	var id string
	if err := s.db.QueryRowContext(r.Context(), `INSERT INTO tasks(organization_id,project_id,title,description,assignee_user_id,status,priority,due_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`, p.OrgID, in.ProjectID, in.Title, in.Description, assignee, in.Status, in.Priority, due).Scan(&id); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "title": in.Title, "status": in.Status})
}

func (s *Server) handleApprovals(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,title,target_type,target_id,status,comment,created_at FROM approvals WHERE organization_id=$1 ORDER BY created_at DESC`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	type approval struct {
		ID, Title, TargetType, TargetID, Status, Comment string
		CreatedAt                                        time.Time
	}
	out := make([]approval, 0)
	for rows.Next() {
		var v approval
		if err := rows.Scan(&v.ID, &v.Title, &v.TargetType, &v.TargetID, &v.Status, &v.Comment, &v.CreatedAt); err != nil {
			s.internal(w, r, err)
			return
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateApproval(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct{ Title, TargetType, TargetID, ApproverID string }
	if !decode(w, r, &in) {
		return
	}
	if in.Title == "" {
		writeError(w, 422, "invalid title")
		return
	}
	var approver any
	if in.ApproverID != "" {
		approver = in.ApproverID
	}
	var id string
	if err := s.db.QueryRowContext(r.Context(), `INSERT INTO approvals(organization_id,title,target_type,target_id,requester_user_id,approver_user_id) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`, p.OrgID, in.Title, in.TargetType, in.TargetID, p.UserID, approver).Scan(&id); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "status": "pending"})
}

// GUARD

type riskOut struct {
	ID, Title, Description, Severity, Status, OwnerID string
	CreatedAt                                         time.Time
}

func (s *Server) handleRisks(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,title,description,severity,status,coalesce(owner_user_id::text,''),created_at FROM risks WHERE organization_id=$1 AND deleted_at IS NULL ORDER BY created_at DESC`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	out := make([]riskOut, 0)
	for rows.Next() {
		var v riskOut
		if err := rows.Scan(&v.ID, &v.Title, &v.Description, &v.Severity, &v.Status, &v.OwnerID, &v.CreatedAt); err != nil {
			s.internal(w, r, err)
			return
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
}
func (s *Server) handleCreateRisk(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct{ Title, Description, Severity, Status, OwnerID string }
	if !decode(w, r, &in) {
		return
	}
	if in.Title == "" {
		writeError(w, 422, "invalid title")
		return
	}
	if in.Severity == "" {
		in.Severity = "medium"
	}
	if in.Status == "" {
		in.Status = "open"
	}
	var owner any
	if in.OwnerID != "" {
		owner = in.OwnerID
	}
	var id string
	if err := s.db.QueryRowContext(r.Context(), `INSERT INTO risks(organization_id,title,description,severity,status,owner_user_id) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`, p.OrgID, in.Title, in.Description, in.Severity, in.Status, owner).Scan(&id); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "title": in.Title, "status": in.Status})
}

func (s *Server) handleFindings(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,title,source,severity,status,evidence,detected_at FROM security_findings WHERE organization_id=$1 ORDER BY detected_at DESC`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	type finding struct {
		ID, Title, Source, Severity, Status string
		Evidence                            any
		DetectedAt                          time.Time
	}
	out := make([]finding, 0)
	for rows.Next() {
		var v finding
		var raw []byte
		if err := rows.Scan(&v.ID, &v.Title, &v.Source, &v.Severity, &v.Status, &raw, &v.DetectedAt); err != nil {
			s.internal(w, r, err)
			return
		}
		_ = json.Unmarshal(raw, &v.Evidence)
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
}
func (s *Server) handleCreateFinding(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct {
		Title, Source, Severity, Status string
		Evidence                        any
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Title == "" {
		writeError(w, 422, "invalid title")
		return
	}
	if in.Source == "" {
		in.Source = "manual"
	}
	if in.Severity == "" {
		in.Severity = "medium"
	}
	if in.Status == "" {
		in.Status = "open"
	}
	raw, _ := json.Marshal(in.Evidence)
	if in.Evidence == nil {
		raw = []byte("{}")
	}
	var id string
	if err := s.db.QueryRowContext(r.Context(), `INSERT INTO security_findings(organization_id,title,source,severity,status,evidence) VALUES($1,$2,$3,$4,$5,$6::jsonb) RETURNING id`, p.OrgID, in.Title, in.Source, in.Severity, in.Status, string(raw)).Scan(&id); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "status": in.Status})
}

func (s *Server) handlePolicies(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,name,rule,enabled FROM guard_policies WHERE organization_id=$1 ORDER BY name`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	type policy struct {
		ID, Name, Rule string
		Enabled        bool
	}
	out := make([]policy, 0)
	for rows.Next() {
		var v policy
		if err := rows.Scan(&v.ID, &v.Name, &v.Rule, &v.Enabled); err != nil {
			s.internal(w, r, err)
			return
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
}
func (s *Server) handleCreatePolicy(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct {
		Name, Rule string
		Enabled    bool
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Name == "" || in.Rule == "" {
		writeError(w, 422, "invalid policy")
		return
	}
	var id string
	if err := s.db.QueryRowContext(r.Context(), `INSERT INTO guard_policies(organization_id,name,rule,enabled) VALUES($1,$2,$3,$4) RETURNING id`, p.OrgID, in.Name, in.Rule, in.Enabled).Scan(&id); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "name": in.Name})
}

// NEXUS

type integrationOut struct {
	ID, Name, Provider, Status string
	CreatedAt                  time.Time
}

func (s *Server) handleIntegrations(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,name,provider,status,created_at FROM integrations WHERE organization_id=$1 ORDER BY created_at DESC`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	out := make([]integrationOut, 0)
	for rows.Next() {
		var v integrationOut
		if err := rows.Scan(&v.ID, &v.Name, &v.Provider, &v.Status, &v.CreatedAt); err != nil {
			s.internal(w, r, err)
			return
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
}
func (s *Server) handleCreateIntegration(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct {
		Name, Provider, Status string
		Config                 any
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Name == "" || in.Provider == "" {
		writeError(w, 422, "invalid integration")
		return
	}
	if in.Status == "" {
		in.Status = "pending"
	}
	raw, _ := json.Marshal(in.Config)
	if in.Config == nil {
		raw = []byte("{}")
	}
	var id string
	if err := s.db.QueryRowContext(r.Context(), `INSERT INTO integrations(organization_id,name,provider,status,config) VALUES($1,$2,$3,$4,$5::jsonb) RETURNING id`, p.OrgID, in.Name, in.Provider, in.Status, string(raw)).Scan(&id); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "name": in.Name, "status": in.Status})
}

func (s *Server) handleWebhooks(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,name,target_url,events,enabled FROM webhooks WHERE organization_id=$1 ORDER BY created_at DESC`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	type webhook struct {
		ID, Name, TargetURL string
		Events              []string
		Enabled             bool
	}
	out := make([]webhook, 0)
	for rows.Next() {
		var v webhook
		if err := rows.Scan(&v.ID, &v.Name, &v.TargetURL, pq.Array(&v.Events), &v.Enabled); err != nil {
			s.internal(w, r, err)
			return
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
}
func (s *Server) handleCreateWebhook(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct {
		Name, TargetURL string
		Events          []string
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Name == "" || in.TargetURL == "" {
		writeError(w, 422, "invalid webhook")
		return
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		s.internal(w, r, err)
		return
	}
	sum := sha256.Sum256(secret)
	var id string
	if err := s.db.QueryRowContext(r.Context(), `INSERT INTO webhooks(organization_id,name,target_url,secret_hash,events) VALUES($1,$2,$3,$4,$5) RETURNING id`, p.OrgID, in.Name, in.TargetURL, hex.EncodeToString(sum[:]), in.Events).Scan(&id); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "secret": hex.EncodeToString(secret)})
}

func (s *Server) handleAPIKeys(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,name,key_prefix,enabled,expires_at FROM api_keys WHERE organization_id=$1 ORDER BY created_at DESC`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	type key struct {
		ID, Name, Prefix string
		Enabled          bool
		ExpiresAt        sql.NullTime
	}
	out := make([]map[string]any, 0)
	for rows.Next() {
		var v key
		if err := rows.Scan(&v.ID, &v.Name, &v.Prefix, &v.Enabled, &v.ExpiresAt); err != nil {
			s.internal(w, r, err)
			return
		}
		out = append(out, map[string]any{"id": v.ID, "name": v.Name, "key_prefix": v.Prefix, "enabled": v.Enabled, "expires_at": v.ExpiresAt.Time})
	}
	writeJSON(w, http.StatusOK, out)
}
func (s *Server) handleCreateAPIKey(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct{ Name string }
	if !decode(w, r, &in) {
		return
	}
	if in.Name == "" {
		writeError(w, 422, "invalid key name")
		return
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		s.internal(w, r, err)
		return
	}
	plain := hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(plain))
	var id string
	if err := s.db.QueryRowContext(r.Context(), `INSERT INTO api_keys(organization_id,name,key_prefix,key_hash) VALUES($1,$2,$3,$4) RETURNING id`, p.OrgID, in.Name, "fa_"+plain[:8], hex.EncodeToString(sum[:])).Scan(&id); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "name": in.Name, "key": "fa_" + plain})
}
