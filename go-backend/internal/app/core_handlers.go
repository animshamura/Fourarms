package app

import (
	"database/sql"
	"errors"
	"net/http"
	"time"
	"unicode/utf8"
)

type department struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type employee struct {
	ID           string  `json:"id"`
	FullName     string  `json:"full_name"`
	Title        string  `json:"title"`
	DepartmentID *string `json:"department_id"`
}

type auditEntry struct {
	ID          string    `json:"id"`
	ActorUserID *string   `json:"actor_user_id"`
	Action      string    `json:"action"`
	TargetType  string    `json:"target_type"`
	TargetID    string    `json:"target_id"`
	CreatedAt   time.Time `json:"created_at"`
}

func (s *Server) handleListDepartments(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id, name FROM departments
		WHERE organization_id=$1 AND deleted_at IS NULL ORDER BY name`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	out := make([]department, 0)
	for rows.Next() {
		var d department
		if err := rows.Scan(&d.ID, &d.Name); err != nil {
			s.internal(w, r, err)
			return
		}
		out = append(out, d)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateDepartment(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &in) {
		return
	}
	if n := utf8.RuneCountInString(in.Name); n < 1 || n > 200 {
		writeError(w, http.StatusUnprocessableEntity, "invalid name")
		return
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	var d department
	if err := tx.QueryRowContext(ctx, `INSERT INTO departments (organization_id, name) VALUES ($1,$2) RETURNING id, name`,
		p.OrgID, in.Name).Scan(&d.ID, &d.Name); err != nil {
		if pgCode(err) == pgUniqueViolation {
			writeError(w, http.StatusConflict, "Department already exists")
			return
		}
		s.internal(w, r, err)
		return
	}
	if err := audit(ctx, tx, p.OrgID, p.UserID, "department.created", "department", d.ID, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (s *Server) handleListEmployees(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id, full_name, title, department_id FROM employees
		WHERE organization_id=$1 AND deleted_at IS NULL ORDER BY full_name`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	out := make([]employee, 0)
	for rows.Next() {
		var e employee
		var dep sql.NullString
		if err := rows.Scan(&e.ID, &e.FullName, &e.Title, &dep); err != nil {
			s.internal(w, r, err)
			return
		}
		if dep.Valid {
			e.DepartmentID = &dep.String
		}
		out = append(out, e)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateEmployee(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct {
		FullName     string  `json:"full_name"`
		Title        string  `json:"title"`
		DepartmentID *string `json:"department_id"`
	}
	if !decode(w, r, &in) {
		return
	}
	if n := utf8.RuneCountInString(in.FullName); n < 1 || n > 200 || utf8.RuneCountInString(in.Title) > 200 {
		writeError(w, http.StatusUnprocessableEntity, "invalid input")
		return
	}
	ctx := r.Context()
	if in.DepartmentID != nil {
		if !uuidRe.MatchString(*in.DepartmentID) {
			writeError(w, http.StatusUnprocessableEntity, "Unknown department")
			return
		}
		// A department from another tenant is indistinguishable from a missing one.
		var one int
		err := s.db.QueryRowContext(ctx, `SELECT 1 FROM departments WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`,
			*in.DepartmentID, p.OrgID).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusUnprocessableEntity, "Unknown department")
			return
		} else if err != nil {
			s.internal(w, r, err)
			return
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	e := employee{FullName: in.FullName, Title: in.Title, DepartmentID: in.DepartmentID}
	if err := tx.QueryRowContext(ctx, `INSERT INTO employees (organization_id, department_id, full_name, title)
		VALUES ($1,$2,$3,$4) RETURNING id`, p.OrgID, in.DepartmentID, in.FullName, in.Title).Scan(&e.ID); err != nil {
		if pgCode(err) == pgFKViolation {
			writeError(w, http.StatusUnprocessableEntity, "Unknown department")
			return
		}
		s.internal(w, r, err)
		return
	}
	if err := audit(ctx, tx, p.OrgID, p.UserID, "employee.created", "employee", e.ID, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

func (s *Server) handleListAudit(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id, actor_user_id, action, target_type, target_id, created_at
		FROM audit_logs WHERE organization_id=$1 ORDER BY created_at DESC, id LIMIT 200`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	out := make([]auditEntry, 0)
	for rows.Next() {
		var a auditEntry
		var actor sql.NullString
		if err := rows.Scan(&a.ID, &actor, &a.Action, &a.TargetType, &a.TargetID, &a.CreatedAt); err != nil {
			s.internal(w, r, err)
			return
		}
		if actor.Valid {
			a.ActorUserID = &actor.String
		}
		out = append(out, a)
	}
	writeJSON(w, http.StatusOK, out)
}
