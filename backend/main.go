package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pulsewatch/backend/internal/checker"
	"github.com/pulsewatch/backend/internal/config"
	"github.com/pulsewatch/backend/internal/database"
	"github.com/pulsewatch/backend/internal/mailer"
	"github.com/pulsewatch/backend/internal/router"
	"github.com/pulsewatch/backend/internal/scheduler"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if cfg.AllowPrivateTargets {
		log.Println("WARNING: ALLOW_PRIVATE_TARGETS is on. SSRF protection is disabled. Development only.")
	}
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sched := scheduler.New(db, checker.New(cfg.AllowPrivateTargets), cfg.WorkerCount, cfg.RetentionDays)
	sched.EmailAlerts = cfg.SMTP.Enabled()
	go mailer.Run(ctx, db, cfg.SMTP)
	if cfg.SMTP.Enabled() {
		go sched.RunServerAlerts(ctx)
	}
	schedDone := make(chan struct{})
	go func() {
		sched.Run(ctx)
		close(schedDone)
	}()

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router.New(db, cfg),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		log.Printf("PulseWatch API listening on :%s (%s)", cfg.Port, cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	select {
	case <-schedDone:
	case <-shutdownCtx.Done():
		log.Println("scheduler did not stop in time")
	}
}
