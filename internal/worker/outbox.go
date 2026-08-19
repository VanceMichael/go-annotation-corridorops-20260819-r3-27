package worker

import (
	"context"
	"corridorops/internal/domain/outbox"
	"corridorops/internal/store"
	"fmt"
	"sync"
	"time"

	"corridorops/internal/fault"
)

type Publisher interface {
	Publish(context.Context, string, []byte) error
}
type LogPublisher struct{}

func (LogPublisher) Publish(ctx context.Context, topic string, payload []byte) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if topic == "" || len(payload) == 0 {
		return fmt.Errorf("topic and payload are required")
	}
	return nil
}

type OutboxWorker struct {
	db        *store.Database
	publisher Publisher
	interval  time.Duration
	batch     int
	wg        sync.WaitGroup
}

func NewOutboxWorker(db *store.Database, publisher Publisher, interval time.Duration, batch int) *OutboxWorker {
	return &OutboxWorker{db: db, publisher: publisher, interval: interval, batch: batch}
}
func (w *OutboxWorker) Run(ctx context.Context) {
	w.wg.Add(1)
	defer w.wg.Done()
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = w.Process(ctx)
		}
	}
}
func (w *OutboxWorker) Wait() { w.wg.Wait() }
func (w *OutboxWorker) WaitContext(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		w.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (w *OutboxWorker) Process(ctx context.Context) error {
	now := time.Now().UTC()
	repository := store.NewJobRepository(w.db)
	jobs, corrupt, err := repository.Due(ctx, now, w.batch)
	if err != nil {
		return err
	}
	failures := make([]error, 0, len(corrupt)+len(jobs))
	for _, value := range corrupt {
		failures = append(failures, fault.Wrap(fault.CodeInternal, "outbox.process", "decode queued job", value.Cause))
		if err := repository.Quarantine(ctx, value, now); err != nil {
			failures = append(failures, err)
		}
	}
	for _, job := range jobs {
		if job.AvailableAt.After(now) {
			continue
		}
		if err := ctx.Err(); err != nil {
			failures = append(failures, err)
			break
		}
		claimed, ok, err := repository.Claim(ctx, job, now)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if !ok {
			continue
		}
		if err := w.processOne(ctx, claimed); err != nil {
			failures = append(failures, err)
		}
	}
	return fault.Join(fault.CodeUnavailable, "outbox.process", "one or more outbox jobs failed", failures...)
}
func (w *OutboxWorker) processOne(ctx context.Context, job outbox.Job) error {
	err := safePublish(w.publisher, ctx, job.Topic, []byte(job.Payload))
	previous := job.Version
	job = job.AfterPublish(time.Now().UTC(), err)
	if updateErr := store.NewJobRepository(w.db).Update(ctx, job, previous); updateErr != nil {
		return updateErr
	}
	if err != nil {
		return fault.Wrap(fault.CodeUnavailable, "outbox.publish", "publisher rejected job", err)
	}
	return nil
}

func safePublish(publisher Publisher, ctx context.Context, topic string, payload []byte) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = fmt.Errorf("publisher panic: %v", value)
		}
	}()
	return publisher.Publish(ctx, topic, payload)
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
