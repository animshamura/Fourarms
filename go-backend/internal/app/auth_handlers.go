package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fourarms/backend/internal/auth"
	"github.com/lib/pq"
)

var roleDefaults = map[string][]string{
	"Admin":  {"org:manage", "user:manage", "department:read", "department:write", "department:delete", "employee:read", "employee:write", "employee:delete", "audit:read", "team:read", "team:write", "invitation:manage", "notification:read", "intel:read", "intel:write", "flow:read", "flow:write", "guard:read", "guard:write", "nexus:read", "nexus:write"},
	"Member": {"department:read", "employee:read", "team:read", "notification:read", "intel:read", "flow:read", "guard:read", "nexus:read"},
}

func validEmail(e string) (string, bool) {
	a, err := mail.ParseAddress(e)
	if err != nil || a.Address != e || len(e) > 320 {
		return "", false
	}
	return strings.ToLower(e), true
}

func validPassword(p string) bool { n := utf8.RuneCountInString(p); return n >= 12 && n <= 128 }

type tokenOut struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

func (s *Server) issue(userID, orgID string) (tokenOut, error) {
	t, err := auth.NewToken(s.cfg.JWTSecret, userID, orgID, s.cfg.TokenTTL, time.Now())
	return tokenOut{AccessToken: t, TokenType: "bearer"}, err
}

func audit(ctx context.Context, q interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, orgID, actor, action, targetType, targetID string, detail string) error {
	var actorArg any
	if actor != "" {
		actorArg = actor
	}
	if detail == "" {
		detail = "{}"
	}
	_, err := q.ExecContext(ctx, `INSERT INTO audit_logs (organization_id, actor_user_id, action, target_type, target_id, detail)
		VALUES ($1,$2,$3,$4,$5,$6::jsonb)`, orgID, actorArg, action, targetType, targetID, detail)
	return err
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var in struct {
		OrganizationName string `json:"organization_name"`
		OrganizationSlug string `json:"organization_slug"`
		Email            string `json:"email"`
		FullName         string `json:"full_name"`
		Password         string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	email, ok := validEmail(in.Email)
	n := utf8.RuneCountInString(in.OrganizationName)
	f := utf8.RuneCountInString(in.FullName)
	if !ok || !slugRe.MatchString(in.OrganizationSlug) || n < 2 || n > 200 || f < 1 || f > 200 || !validPassword(in.Password) {
		writeError(w, http.StatusUnprocessableEntity, "invalid input (password must be 12-128 characters)")
		return
	}
	hash, err := auth.HashPassword(in.Password, s.cfg.PasswordIterations)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()

	var orgID, userID string
	if err := tx.QueryRowContext(ctx, `INSERT INTO organizations (name, slug) VALUES ($1,$2) RETURNING id`,
		in.OrganizationName, in.OrganizationSlug).Scan(&orgID); err != nil {
		if pgCode(err) == pgUniqueViolation {
			writeError(w, http.StatusConflict, "Organization slug already taken")
			return
		}
		s.internal(w, r, err)
		return
	}
	roleIDs := map[string]string{}
	for name, perms := range roleDefaults {
		var rid string
		if err := tx.QueryRowContext(ctx, `INSERT INTO roles (organization_id, name) VALUES ($1,$2) RETURNING id`, orgID, name).Scan(&rid); err != nil {
			s.internal(w, r, err)
			return
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO role_permissions (role_id, permission_id)
			SELECT $1, id FROM permissions WHERE code = ANY($2)`, rid, pq.Array(perms)); err != nil {
			s.internal(w, r, err)
			return
		}
		roleIDs[name] = rid
	}
	if err := tx.QueryRowContext(ctx, `INSERT INTO users (organization_id, email, full_name, password_hash)
		VALUES ($1,$2,$3,$4) RETURNING id`, orgID, email, in.FullName, hash).Scan(&userID); err != nil {
		s.internal(w, r, err)
		return
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO user_roles (user_id, role_id, organization_id) VALUES ($1,$2,$3)`,
		userID, roleIDs["Admin"], orgID); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := audit(ctx, tx, orgID, userID, "org.registered", "organization", orgID, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	tok, err := s.issue(userID, orgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, tok)
}

// dummyHash lets login do equal work for unknown accounts (timing parity).
var dummyHash string

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		OrganizationSlug string `json:"organization_slug"`
		Email            string `json:"email"`
		Password         string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	fail := func() { writeError(w, http.StatusUnauthorized, "Invalid credentials") }
	email := strings.ToLower(in.Email)
	var userID, orgID, hash string
	err := s.db.QueryRowContext(r.Context(), `SELECT u.id, u.organization_id, u.password_hash
		FROM users u JOIN organizations o ON o.id = u.organization_id
		WHERE o.slug=$1 AND u.email=$2 AND u.is_active AND u.deleted_at IS NULL AND o.deleted_at IS NULL`,
		in.OrganizationSlug, email).Scan(&userID, &orgID, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		if dummyHash == "" {
			dummyHash, _ = auth.HashPassword("dummy-password-value", s.cfg.PasswordIterations)
		}
		auth.VerifyPassword(in.Password, dummyHash)
		fail()
		return
	}
	if err != nil {
		s.internal(w, r, err)
		return
	}
	if !auth.VerifyPassword(in.Password, hash) {
		fail()
		return
	}
	if err := audit(r.Context(), s.db, orgID, userID, "auth.login", "user", userID, ""); err != nil {
		s.internal(w, r, err)
		return
	}
	tok, err := s.issue(userID, orgID)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, tok)
}

// authed authenticates the bearer token against the database on every request
// (so deactivation takes effect immediately) and enforces an optional permission.
func (s *Server) authed(perm string, h func(http.ResponseWriter, *http.Request, *Principal)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		hdr := r.Header.Get("Authorization")
		if !strings.HasPrefix(hdr, "Bearer ") {
			writeError(w, http.StatusUnauthorized, "Not authenticated")
			return
		}
		claims, err := auth.ParseToken(s.cfg.JWTSecret, strings.TrimPrefix(hdr, "Bearer "), time.Now())
		if err != nil {
			writeError(w, http.StatusUnauthorized, "Invalid token")
			return
		}
		var orgID string
		err = s.db.QueryRowContext(r.Context(), `SELECT organization_id FROM users
			WHERE id=$1 AND is_active AND deleted_at IS NULL`, claims.Sub).Scan(&orgID)
		if err != nil || orgID != claims.Org {
			if err != nil && !errors.Is(err, sql.ErrNoRows) && pgCode(err) != "22P02" {
				s.internal(w, r, err)
				return
			}
			writeError(w, http.StatusUnauthorized, "Invalid token")
			return
		}
		rows, err := s.db.QueryContext(r.Context(), `SELECT DISTINCT p.code FROM user_roles ur
			JOIN role_permissions rp ON rp.role_id = ur.role_id
			JOIN permissions p ON p.id = rp.permission_id WHERE ur.user_id=$1`, claims.Sub)
		if err != nil {
			s.internal(w, r, err)
			return
		}
		defer rows.Close()
		p := &Principal{UserID: claims.Sub, OrgID: orgID, Perms: map[string]bool{}}
		for rows.Next() {
			var c string
			if err := rows.Scan(&c); err != nil {
				s.internal(w, r, err)
				return
			}
			p.Perms[c] = true
		}
		if perm != "" && !p.Perms[perm] {
			writeError(w, http.StatusForbidden, "Missing permission")
			return
		}
		h(w, r, p)
	}
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request, p *Principal) {
	var id, email, name, org string
	if err := s.db.QueryRowContext(r.Context(), `SELECT id, email, full_name, organization_id FROM users WHERE id=$1 AND organization_id=$2`,
		p.UserID, p.OrgID).Scan(&id, &email, &name, &org); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id, "email": email, "full_name": name, "organization_id": org})
}

func (s *Server) handleMyPermissions(w http.ResponseWriter, r *http.Request, p *Principal) {
	out := make([]string, 0, len(p.Perms))
	for c := range p.Perms {
		out = append(out, c)
	}
	sort.Strings(out)
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request, p *Principal) {
	var in struct {
		Email    string `json:"email"`
		FullName string `json:"full_name"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Role == "" {
		in.Role = "Member"
	}
	email, ok := validEmail(in.Email)
	f := utf8.RuneCountInString(in.FullName)
	if !ok || f < 1 || f > 200 || !validPassword(in.Password) {
		writeError(w, http.StatusUnprocessableEntity, "invalid input (password must be 12-128 characters)")
		return
	}
	ctx := r.Context()
	var roleID string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM roles WHERE organization_id=$1 AND name=$2`, p.OrgID, in.Role).Scan(&roleID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusUnprocessableEntity, "Unknown role")
		return
	} else if err != nil {
		s.internal(w, r, err)
		return
	}
	hash, err := auth.HashPassword(in.Password, s.cfg.PasswordIterations)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	defer tx.Rollback()
	var uid string
	if err := tx.QueryRowContext(ctx, `INSERT INTO users (organization_id, email, full_name, password_hash)
		VALUES ($1,$2,$3,$4) RETURNING id`, p.OrgID, email, in.FullName, hash).Scan(&uid); err != nil {
		if pgCode(err) == pgUniqueViolation {
			writeError(w, http.StatusConflict, "Email already in use")
			return
		}
		s.internal(w, r, err)
		return
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO user_roles (user_id, role_id, organization_id) VALUES ($1,$2,$3)`, uid, roleID, p.OrgID); err != nil {
		s.internal(w, r, err)
		return
	}
	detail, _ := json.Marshal(map[string]string{"role": in.Role})
	if err := audit(ctx, tx, p.OrgID, p.UserID, "user.created", "user", uid, string(detail)); err != nil {
		s.internal(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": uid, "email": email, "full_name": in.FullName, "organization_id": p.OrgID})
}
