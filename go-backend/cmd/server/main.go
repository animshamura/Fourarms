package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/fourarms/backend/internal/app"
	"github.com/fourarms/backend/internal/auth"
	"github.com/fourarms/backend/internal/db"
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	secret := os.Getenv("FOURARMS_JWT_SECRET")
	if len(secret) < 32 {
		log.Error("FOURARMS_JWT_SECRET must be set to at least 32 characters")
		os.Exit(1)
	}
	dsn := env("FOURARMS_DATABASE_URL", "postgres://fourarms:fourarms@localhost:5432/fourarms?sslmode=disable")
	d, err := db.Open(dsn)
	if err != nil {
		log.Error("database connection failed", "err", err)
		os.Exit(1)
	}
	if err := db.Migrate(context.Background(), d); err != nil {
		log.Error("migration failed", "err", err)
		os.Exit(1)
	}
	rate, _ := strconv.Atoi(env("FOURARMS_AUTH_RATE_PER_MINUTE", "20"))
	srv := app.NewServer(d, app.Config{
		JWTSecret:          []byte(secret),
		PasswordIterations: auth.DefaultIterations,
		AuthRatePerMinute:  rate,
		CORSOrigin:         os.Getenv("FOURARMS_CORS_ORIGIN"),
	}, log)
	httpSrv := &http.Server{
		Addr: ":" + env("PORT", "8080"), Handler: srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}
	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "err", err)
			os.Exit(1)
		}
	}()
	log.Info("listening", "addr", httpSrv.Addr)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
}
