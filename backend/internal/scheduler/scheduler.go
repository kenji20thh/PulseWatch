package scheduler

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/pulsewatch/backend/internal/checker"
	"github.com/pulsewatch/backend/internal/models"
	"gorm.io/gorm"
)

// claimSQL atomically selects due monitors and pushes their next_check_at forward.
// FOR UPDATE SKIP LOCKED makes this safe with several API instances: no monitor is claimed twice.
const claimSQL = `
UPDATE monitors m
SET next_check_at = NOW() + (m.interval_seconds * INTERVAL '1 second')
WHERE m.id IN (
	SELECT id FROM monitors
	WHERE paused = false AND (next_check_at IS NULL OR next_check_at <= NOW())
	ORDER BY next_check_at NULLS FIRST
	LIMIT ?
	FOR UPDATE SKIP LOCKED
)
RETURNING m.*`

type Scheduler struct {
	EmailAlerts bool // queue an email when an incident changes

	db            *gorm.DB
	chk           *checker.Checker
	workers       int
	retentionDays int
	tick          time.Duration
	jobs          chan models.Monitor
}

func New(db *gorm.DB, chk *checker.Checker, workers, retentionDays int) *Scheduler {
	if workers < 1 {
		workers = 1
	}
	return &Scheduler{
		db: db, chk: chk, workers: workers, retentionDays: retentionDays,
		tick: 5 * time.Second,
		jobs: make(chan models.Monitor, workers*2),
	}
}

// Run blocks until ctx is cancelled, then waits for in-flight checks to finish.
func (s *Scheduler) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for i := 0; i < s.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for m := range s.jobs {
				s.process(ctx, m)
			}
		}()
	}
	go s.retentionLoop(ctx)
	log.Printf("scheduler started: %d workers, %d-day retention", s.workers, s.retentionDays)

	ticker := time.NewTicker(s.tick)
	defer ticker.Stop()
	s.dispatch(ctx)
	for {
		select {
		case <-ctx.Done():
			close(s.jobs)
			wg.Wait()
			log.Println("scheduler stopped")
			return
		case <-ticker.C:
			s.dispatch(ctx)
		}
	}
}

func (s *Scheduler) dispatch(ctx context.Context) {
	free := cap(s.jobs) - len(s.jobs) // never claim more than the workers can take
	if free <= 0 {
		return
	}
	var due []models.Monitor
	if err := s.db.Raw(claimSQL, free).Scan(&due).Error; err != nil {
		log.Printf("scheduler: claim failed: %v", err)
		return
	}
	for _, m := range due {
		select {
		case s.jobs <- m:
		case <-ctx.Done():
			return
		}
	}
}

func (s *Scheduler) process(ctx context.Context, m models.Monitor) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("scheduler: panic while checking monitor %s: %v", m.ID, r)
		}
	}()

	var headers map[string]string
	_ = json.Unmarshal([]byte(m.Headers), &headers)

	res := s.chk.Check(ctx, checker.Input{
		URL: m.URL, Method: m.Method, Headers: headers, Body: m.Body,
		ExpectedStatus: m.ExpectedStatus, Keyword: m.Keyword,
		Timeout: time.Duration(m.TimeoutSeconds) * time.Second,
	})
	if ctx.Err() != nil {
		return // shutting down: an aborted check is not a failure
	}

	o := nextState(m.Status, m.ConsecutiveFailures, m.ConsecutiveSlow, m.FailureThreshold, m.SlowThresholdMs, res)
	now := time.Now()

	var lastMs any // NULL unless a response was actually received
	if res.StatusCode > 0 {
		lastMs = res.ResponseMs
	}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		upd := tx.Model(&models.Monitor{}).Where("id = ? AND paused = false", m.ID).Updates(map[string]any{
			"status":               o.Status,
			"consecutive_failures": o.ConsecutiveFailures,
			"consecutive_slow":     o.ConsecutiveSlow,
			"last_checked_at":      now,
			"last_response_ms":     lastMs,
			"last_error":           res.ErrorMessage,
		})
		if upd.Error != nil {
			return upd.Error
		}
		if upd.RowsAffected == 0 {
			return nil // deleted or paused while the check was running: drop the result
		}
		if err := handleIncident(tx, m, o, res, now, s.EmailAlerts); err != nil {
			return err
		}
		return tx.Create(&models.CheckResult{
			MonitorID: m.ID, CheckedAt: now, Success: res.Success, StatusCode: res.StatusCode,
			ResponseMs: res.ResponseMs, ErrorType: res.ErrorType, ErrorMessage: res.ErrorMessage,
			Region: "local",
		}).Error
	})
	if err != nil {
		log.Printf("scheduler: saving result for monitor %s failed: %v", m.ID, err)
	}
}

func (s *Scheduler) retentionLoop(ctx context.Context) {
	timer := time.NewTimer(time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			s.purge()
			timer.Reset(24 * time.Hour)
		}
	}
}

func (s *Scheduler) purge() {
	cutoff := time.Now().AddDate(0, 0, -s.retentionDays)
	if err := s.db.Exec(`DELETE FROM server_metrics WHERE at < ?`, cutoff).Error; err != nil {
		log.Printf("retention: server metrics purge failed: %v", err)
	}
	const batch = 10000
	var total int64
	for {
		res := s.db.Exec(`DELETE FROM check_results WHERE id IN (SELECT id FROM check_results WHERE checked_at < ? LIMIT ?)`, cutoff, batch)
		if res.Error != nil {
			log.Printf("retention: purge failed: %v", res.Error)
			return
		}
		total += res.RowsAffected
		if res.RowsAffected < batch {
			break
		}
	}
	if total > 0 {
		log.Printf("retention: deleted %d check results older than %d days", total, s.retentionDays)
	}
}
