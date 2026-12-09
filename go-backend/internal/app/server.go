// Package app contains the HTTP API for FOUR ARMS CORE.
package app

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"sync"
	"time"

	"github.com/lib/pq"
)

type Config struct {
	JWTSecret          []byte
	TokenTTL           time.Duration
	PasswordIterations int
	AuthRatePerMinute  int // per client IP, on register/login; 0 disables
	CORSOrigin         string
}

type Server struct {
	db      *sql.DB
	cfg     Config
	log     *slog.Logger
	limiter *rateLimiter
}

func NewServer(db *sql.DB, cfg Config, log *slog.Logger) *Server {
	if cfg.TokenTTL == 0 {
		cfg.TokenTTL = 30 * time.Minute
	}
	return &Server{db: db, cfg: cfg, log: log, limiter: newRateLimiter(cfg.AuthRatePerMinute)}
}

type Principal struct {
	UserID, OrgID string
	Perms         map[string]bool
}

type ctxKey int

const (
	principalKey ctxKey = iota
	requestIDKey
)

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if err := s.db.PingContext(r.Context()); err != nil {
			writeError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/v1/auth/register", s.rateLimited(s.handleRegister))
	mux.HandleFunc("POST /api/v1/auth/login", s.rateLimited(s.handleLogin))
	mux.HandleFunc("GET /api/v1/me", s.authed("", s.handleMe))
	mux.HandleFunc("GET /api/v1/me/permissions", s.authed("", s.handleMyPermissions))
	mux.HandleFunc("POST /api/v1/users", s.authed("user:manage", s.handleCreateUser))
	mux.HandleFunc("GET /api/v1/departments", s.authed("department:read", s.handleListDepartments))
	mux.HandleFunc("POST /api/v1/departments", s.authed("department:write", s.handleCreateDepartment))
	mux.HandleFunc("GET /api/v1/employees", s.authed("employee:read", s.handleListEmployees))
	mux.HandleFunc("POST /api/v1/employees", s.authed("employee:write", s.handleCreateEmployee))
	mux.HandleFunc("GET /api/v1/audit-logs", s.authed("audit:read", s.handleListAudit))
	return s.withCommon(mux)
}

// ---- middleware ----

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(c int) { w.status = c; w.ResponseWriter.WriteHeader(c) }

func (s *Server) withCommon(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 8)
		_, _ = rand.Read(b)
		id := hex.EncodeToString(b)
		w.Header().Set("X-Request-ID", id)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if s.cfg.CORSOrigin != "" {
			w.Header().Set("Access-Control-Allow-Origin", s.cfg.CORSOrigin)
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		sw := &statusWriter{ResponseWriter: w, status: 200}
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Error("panic", "request_id", id, "panic", rec)
				writeError(sw, http.StatusInternalServerError, "internal error")
			}
			// Never log headers, bodies or query strings: they may carry credentials.
			s.log.Info("request", "request_id", id, "method", r.Method, "path", r.URL.Path, "status", sw.status)
		}()
		next.ServeHTTP(sw, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))
	})
}

type rateLimiter struct {
	mu     sync.Mutex
	limit  int
	window map[string]*bucket
}
type bucket struct {
	start time.Time
	n     int
}

func newRateLimiter(limit int) *rateLimiter { return &rateLimiter{limit: limit, window: map[string]*bucket{}} }

func (l *rateLimiter) allow(key string, now time.Time) bool {
	if l.limit <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.window[key]
	if b == nil || now.Sub(b.start) >= time.Minute {
		if len(l.window) > 10000 { // bound memory
			l.window = map[string]*bucket{}
		}
		l.window[key] = &bucket{start: now, n: 1}
		return true
	}
	b.n++
	return b.n <= l.limit
}

// rateLimited keys on the TCP peer address. Behind a reverse proxy, terminate and
// pass the real client address at the proxy layer; X-Forwarded-For is NOT trusted here.
func (s *Server) rateLimited(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		if !s.limiter.allow(host, time.Now()) {
			w.Header().Set("Retry-After", "60")
			writeError(w, http.StatusTooManyRequests, "too many requests")
			return
		}
		h(w, r)
	}
}

// ---- JSON helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"detail": msg})
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid request body")
		return false
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusUnprocessableEntity, "invalid request body")
		return false
	}
	return true
}

var (
	slugRe = regexp.MustCompile(`^[a-z0-9-]{2,100}$`)
	uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

func pgCode(err error) string {
	var pe *pq.Error
	if errors.As(err, &pe) {
		return string(pe.Code)
	}
	return ""
}

const (
	pgUniqueViolation = "23505"
	pgFKViolation     = "23503"
)

func (s *Server) internal(w http.ResponseWriter, r *http.Request, err error) {
	id, _ := r.Context().Value(requestIDKey).(string)
	s.log.Error("internal error", "request_id", id, "err", err)
	writeError(w, http.StatusInternalServerError, "internal error")
}
