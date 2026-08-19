package worker

import (
	"context"
	"sync"
	"time"

	"corridorops/internal/domain/monitoring"
	"corridorops/internal/fault"
	"corridorops/internal/store"
)

type AlarmNotifier interface {
	Notify(context.Context, monitoring.Alarm) error
}

type LogAlarmNotifier struct{}

func (LogAlarmNotifier) Notify(ctx context.Context, alarm monitoring.Alarm) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	return nil
}

type AlarmWorker struct {
	repository *store.MonitoringRepository
	notifier   AlarmNotifier
	interval   time.Duration
	batch      int
	wait       sync.WaitGroup
}

func NewAlarmWorker(db *store.Database, notifier AlarmNotifier, interval time.Duration, batch int) *AlarmWorker {
	return &AlarmWorker{repository: store.NewMonitoringRepository(db), notifier: notifier, interval: interval, batch: batch}
}

func (worker *AlarmWorker) Run(ctx context.Context) {
	worker.wait.Add(1)
	defer worker.wait.Done()
	ticker := time.NewTicker(worker.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = worker.Process(ctx, time.Now().UTC())
		}
	}
}

func (worker *AlarmWorker) Wait() { worker.wait.Wait() }
func (worker *AlarmWorker) WaitContext(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		worker.wait.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (worker *AlarmWorker) Process(ctx context.Context, now time.Time) error {
	alarms, err := worker.repository.OpenAlarms(ctx, now, worker.batch)
	if err != nil {
		return err
	}
	failures := make([]error, 0)
	lease := worker.interval * 4
	if lease < 30*time.Second {
		lease = 30 * time.Second
	}
	for _, alarm := range alarms {
		if alarm.AvailableAt.After(now) {
			continue
		}
		if err := ctx.Err(); err != nil {
			failures = append(failures, err)
			break
		}
		claimed, ok, err := worker.repository.ClaimAlarm(ctx, alarm, now, lease)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if !ok {
			continue
		}
		if err := worker.processOne(ctx, now, claimed); err != nil {
			failures = append(failures, err)
		}
	}
	return fault.JoinUnavailable("alarm.process", "one or more alarm notifications failed", failures...)
}

func (worker *AlarmWorker) processOne(ctx context.Context, now time.Time, alarm monitoring.Alarm) error {
	previous := alarm.Version
	alarm.Version++
	alarm.UpdatedAt = now
	notifyErr := safeNotify(worker.notifier, ctx, alarm)
	if notifyErr == nil {
		alarm.Status = monitoring.AlarmAcknowledged
		alarm.LastError = ""
	} else {
		alarm.Attempts++
		alarm.LastError = notifyErr.Error()
		if alarm.Attempts >= 5 {
			alarm.Status = monitoring.AlarmPermanentFailure
		} else {
			alarm.Status = monitoring.AlarmOpen
			alarm.AvailableAt = now.Add(time.Duration(1<<min(alarm.Attempts, 8)) * time.Second)
		}
	}
	if saveErr := worker.repository.SaveAlarm(ctx, alarm, previous); saveErr != nil {
		return saveErr
	}
	if notifyErr != nil {
		return fault.Wrap(fault.CodeUnavailable, "alarm.notify", "notifier rejected alarm", notifyErr)
	}
	return nil
}

func safeNotify(notifier AlarmNotifier, ctx context.Context, alarm monitoring.Alarm) (err error) {
	defer func() {
		if value := recover(); value != nil {
			err = fault.FromPanic("alarm.notify", value)
		}
	}()
	return notifier.Notify(ctx, alarm)
}
