package app

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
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

// Phase 2 mutation handlers.

func (s *Server) handleUpdateDepartment(w http.ResponseWriter, r *http.Request, p *Principal) {
	id := r.PathValue("id")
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
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	var out department
	err = tx.QueryRowContext(r.Context(), `UPDATE departments SET name=$3, updated_at=now()
		WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL RETURNING id,name`, id, p.OrgID, in.Name).Scan(&out.ID, &out.Name)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Department not found")
		return
	}
	if pgCode(err) == pgUniqueViolation {
		writeError(w, http.StatusConflict, "Department already exists")
		return
	}
	if err != nil {
		s.internal(w, r, err)
		return
	}
	if err := audit(r.Context(), tx, p.OrgID, p.UserID, "department.updated", "department", out.ID, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleDeleteDepartment(w http.ResponseWriter, r *http.Request, p *Principal) {
	id := r.PathValue("id")
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	var exists int
	if err := tx.QueryRowContext(r.Context(), `SELECT 1 FROM departments WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, id, p.OrgID).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Department not found")
		return
	} else if err != nil {
		s.internal(w, r, err)
		return
	}
	if _, err := tx.ExecContext(r.Context(), `UPDATE departments SET deleted_at=now(), updated_at=now() WHERE id=$1 AND organization_id=$2`, id, p.OrgID); err != nil {
		s.internal(w, r, err)
		return
	}
	if _, err := tx.ExecContext(r.Context(), `UPDATE employees SET department_id=NULL, updated_at=now() WHERE organization_id=$1 AND department_id=$2`, p.OrgID, id); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := audit(r.Context(), tx, p.OrgID, p.UserID, "department.deleted", "department", id, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleUpdateEmployee(w http.ResponseWriter, r *http.Request, p *Principal) {
	id := r.PathValue("id")
	var in struct {
		FullName     *string `json:"full_name"`
		Title        *string `json:"title"`
		DepartmentID *string `json:"department_id"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.FullName != nil && (utf8.RuneCountInString(*in.FullName) < 1 || utf8.RuneCountInString(*in.FullName) > 200) {
		writeError(w, http.StatusUnprocessableEntity, "invalid input")
		return
	}
	if in.Title != nil && utf8.RuneCountInString(*in.Title) > 200 {
		writeError(w, http.StatusUnprocessableEntity, "invalid input")
		return
	}
	ctx := r.Context()
	var current employee
	var dep sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT id,full_name,title,department_id FROM employees WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, id, p.OrgID).Scan(&current.ID, &current.FullName, &current.Title, &dep); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Employee not found")
		return
	} else if err != nil {
		s.internal(w, r, err)
		return
	}
	if dep.Valid {
		current.DepartmentID = &dep.String
	}
	fullName, title, departmentID := current.FullName, current.Title, current.DepartmentID
	if in.FullName != nil {
		fullName = *in.FullName
	}
	if in.Title != nil {
		title = *in.Title
	}
	if in.DepartmentID != nil {
		if *in.DepartmentID == "" {
			departmentID = nil
		} else {
			if !uuidRe.MatchString(*in.DepartmentID) {
				writeError(w, http.StatusUnprocessableEntity, "Unknown department")
				return
			}
			var one int
			if err := s.db.QueryRowContext(ctx, `SELECT 1 FROM departments WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, *in.DepartmentID, p.OrgID).Scan(&one); errors.Is(err, sql.ErrNoRows) {
				writeError(w, http.StatusUnprocessableEntity, "Unknown department")
				return
			} else if err != nil {
				s.internal(w, r, err)
				return
			}
			departmentID = in.DepartmentID
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	var out employee
	err = tx.QueryRowContext(ctx, `UPDATE employees SET full_name=$3,title=$4,department_id=$5,updated_at=now()
		WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL RETURNING id,full_name,title,department_id`, id, p.OrgID, fullName, title, departmentID).Scan(&out.ID, &out.FullName, &out.Title, &dep)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Employee not found")
		return
	} else if err != nil {
		s.internal(w, r, err)
		return
	}
	if dep.Valid {
		out.DepartmentID = &dep.String
	}
	if err := audit(ctx, tx, p.OrgID, p.UserID, "employee.updated", "employee", out.ID, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleDeleteEmployee(w http.ResponseWriter, r *http.Request, p *Principal) {
	id := r.PathValue("id")
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	var exists int
	if err := tx.QueryRowContext(r.Context(), `SELECT 1 FROM employees WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, id, p.OrgID).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Employee not found")
		return
	} else if err != nil {
		s.internal(w, r, err)
		return
	}
	if _, err := tx.ExecContext(r.Context(), `UPDATE employees SET deleted_at=now(),updated_at=now() WHERE id=$1 AND organization_id=$2`, id, p.OrgID); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := audit(r.Context(), tx, p.OrgID, p.UserID, "employee.deleted", "employee", id, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Teams

type team struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s *Server) handleListTeams(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,name FROM teams WHERE organization_id=$1 AND deleted_at IS NULL ORDER BY name`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	out := make([]team, 0)
	for rows.Next() {
		var t team
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			s.internal(w, r, err)
			return
		}
		out = append(out, t)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateTeam(w http.ResponseWriter, r *http.Request, p *Principal) {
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
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	var t team
	if err := tx.QueryRowContext(r.Context(), `INSERT INTO teams(organization_id,name) VALUES($1,$2) RETURNING id,name`, p.OrgID, in.Name).Scan(&t.ID, &t.Name); pgCode(err) == pgUniqueViolation {
		writeError(w, http.StatusConflict, "Team already exists")
		return
	} else if err != nil {
		s.internal(w, r, err)
		return
	}
	if err := audit(r.Context(), tx, p.OrgID, p.UserID, "team.created", "team", t.ID, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (s *Server) handleUpdateTeam(w http.ResponseWriter, r *http.Request, p *Principal) {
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
	id := r.PathValue("id")
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	var t team
	if err := tx.QueryRowContext(r.Context(), `UPDATE teams SET name=$3,updated_at=now() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL RETURNING id,name`, id, p.OrgID, in.Name).Scan(&t.ID, &t.Name); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Team not found")
		return
	} else if pgCode(err) == pgUniqueViolation {
		writeError(w, http.StatusConflict, "Team already exists")
		return
	} else if err != nil {
		s.internal(w, r, err)
		return
	}
	if err := audit(r.Context(), tx, p.OrgID, p.UserID, "team.updated", "team", t.ID, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleDeleteTeam(w http.ResponseWriter, r *http.Request, p *Principal) {
	id := r.PathValue("id")
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	var exists int
	if err := tx.QueryRowContext(r.Context(), `SELECT 1 FROM teams WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, id, p.OrgID).Scan(&exists); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Team not found")
		return
	} else if err != nil {
		s.internal(w, r, err)
		return
	}
	if _, err := tx.ExecContext(r.Context(), `UPDATE teams SET deleted_at=now(),updated_at=now() WHERE id=$1 AND organization_id=$2`, id, p.OrgID); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := audit(r.Context(), tx, p.OrgID, p.UserID, "team.deleted", "team", id, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAddTeamMember(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct {
		UserID string `json:"user_id"`
	}
	if !decode(w, r, &in) {
		return
	}
	if !uuidRe.MatchString(in.UserID) {
		writeError(w, http.StatusUnprocessableEntity, "invalid user_id")
		return
	}
	teamID := r.PathValue("id")
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	var teamExists int
	if err := tx.QueryRowContext(r.Context(), `SELECT 1 FROM teams WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, teamID, p.OrgID).Scan(&teamExists); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Team not found")
		return
	} else if err != nil {
		s.internal(w, r, err)
		return
	}
	if _, err := tx.ExecContext(r.Context(), `INSERT INTO team_members(team_id,user_id,organization_id) VALUES($1,$2,$3)`, teamID, in.UserID, p.OrgID); pgCode(err) == pgUniqueViolation {
		writeError(w, http.StatusConflict, "User is already in team")
		return
	} else if pgCode(err) == pgFKViolation {
		writeError(w, http.StatusUnprocessableEntity, "Unknown user")
		return
	} else if err != nil {
		s.internal(w, r, err)
		return
	}
	if err := audit(r.Context(), tx, p.OrgID, p.UserID, "team.member_added", "team", teamID, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"team_id": teamID, "user_id": in.UserID})
}

func (s *Server) handleRemoveTeamMember(w http.ResponseWriter, r *http.Request, p *Principal) {
	teamID, userID := r.PathValue("id"), r.PathValue("userId")
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(r.Context(), `DELETE FROM team_members WHERE team_id=$1 AND user_id=$2 AND organization_id=$3`, teamID, userID, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		writeError(w, http.StatusNotFound, "Team member not found")
		return
	}
	if err := audit(r.Context(), tx, p.OrgID, p.UserID, "team.member_removed", "team", teamID, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Invitations

type invitation struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	RoleName  string    `json:"role_name"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Server) handleListInvitations(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,email,role_name,status,expires_at,created_at FROM invitations WHERE organization_id=$1 ORDER BY created_at DESC`, p.OrgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	out := make([]invitation, 0)
	for rows.Next() {
		var i invitation
		if err := rows.Scan(&i.ID, &i.Email, &i.RoleName, &i.Status, &i.ExpiresAt, &i.CreatedAt); err != nil {
			s.internal(w, r, err)
			return
		}
		out = append(out, i)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateInvitation(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if !decode(w, r, &in) {
		return
	}
	email, ok := validEmail(in.Email)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "invalid email")
		return
	}
	if in.Role == "" {
		in.Role = "Member"
	}
	var roleExists int
	if err := s.db.QueryRowContext(r.Context(), `SELECT 1 FROM roles WHERE organization_id=$1 AND name=$2`, p.OrgID, in.Role).Scan(&roleExists); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusUnprocessableEntity, "Unknown role")
		return
	} else if err != nil {
		s.internal(w, r, err)
		return
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		s.internal(w, r, err)
		return
	}
	token := hex.EncodeToString(b)
	sum := sha256.Sum256([]byte(token))
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	var i invitation
	if err := tx.QueryRowContext(r.Context(), `INSERT INTO invitations(organization_id,email,role_name,token_hash,expires_at) VALUES($1,$2,$3,$4,now()+interval '7 days') RETURNING id,email,role_name,status,expires_at,created_at`, p.OrgID, email, in.Role, hex.EncodeToString(sum[:])).Scan(&i.ID, &i.Email, &i.RoleName, &i.Status, &i.ExpiresAt, &i.CreatedAt); pgCode(err) == pgUniqueViolation {
		writeError(w, http.StatusConflict, "Invitation already pending")
		return
	} else if err != nil {
		s.internal(w, r, err)
		return
	}
	if err := audit(r.Context(), tx, p.OrgID, p.UserID, "invitation.created", "invitation", i.ID, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"invitation": i, "token": token})
}

func (s *Server) handleRevokeInvitation(w http.ResponseWriter, r *http.Request, p *Principal) {
	id := r.PathValue("id")
	tx, err := s.db.BeginTx(r.Context(), nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	var status string
	if err := tx.QueryRowContext(r.Context(), `UPDATE invitations SET status='revoked' WHERE id=$1 AND organization_id=$2 AND status='pending' RETURNING status`, id, p.OrgID).Scan(&status); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "Invitation not found")
		return
	} else if err != nil {
		s.internal(w, r, err)
		return
	}
	if err := audit(r.Context(), tx, p.OrgID, p.UserID, "invitation.revoked", "invitation", id, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Notifications

type notification struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

func (s *Server) handleListNotifications(w http.ResponseWriter, r *http.Request, p *Principal) {
	rows, err := s.db.QueryContext(r.Context(), `SELECT id,title,body,read_at,created_at FROM notifications WHERE organization_id=$1 AND user_id=$2 ORDER BY created_at DESC LIMIT 200`, p.OrgID, p.UserID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer rows.Close()
	out := make([]notification, 0)
	for rows.Next() {
		var n notification
		var readAt sql.NullTime
		if err := rows.Scan(&n.ID, &n.Title, &n.Body, &readAt, &n.CreatedAt); err != nil {
			s.internal(w, r, err)
			return
		}
		if readAt.Valid {
			n.ReadAt = &readAt.Time
		}
		out = append(out, n)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleMarkNotificationRead(w http.ResponseWriter, r *http.Request, p *Principal) {
	id := r.PathValue("id")
	rdb, err := s.db.ExecContext(r.Context(), `UPDATE notifications SET read_at=COALESCE(read_at,now()) WHERE id=$1 AND organization_id=$2 AND user_id=$3`, id, p.OrgID, p.UserID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	n, _ := rdb.RowsAffected()
	if n == 0 {
		writeError(w, http.StatusNotFound, "Notification not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
