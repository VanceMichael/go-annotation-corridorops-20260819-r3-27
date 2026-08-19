package httpapi

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"corridorops/internal/application"
	"corridorops/internal/domain/corridor"
	"corridorops/internal/domain/monitoring"
	"corridorops/internal/domain/segment"
	"corridorops/internal/platform/clock"
	"corridorops/internal/platform/identity"
	"corridorops/internal/store"
)

func newRuntimeServer(t *testing.T) (*Server, *store.Database, monitoring.Sensor, time.Time) {
	t.Helper()
	ctx := context.Background()
	database, err := store.Open(ctx, filepath.Join(t.TempDir(), "http-runtime.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	now := time.Date(2026, 8, 18, 11, 0, 0, 0, time.UTC)
	corridorValue := corridor.Corridor{ID: "corridor-http", TenantID: "tenant-a", Name: "HTTP Corridor", Timezone: "Asia/Shanghai", District: "east", LengthMeters: 900, Status: corridor.StatusActive, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.NewCorridorRepository(database).Create(ctx, corridorValue); err != nil {
		t.Fatal(err)
	}
	segmentValue := segment.Segment{ID: "segment-http", TenantID: "tenant-a", CorridorID: corridorValue.ID, Code: "HTTP-01", RiskScore: 5000, LastServiceAt: now.AddDate(0, -1, 0), Status: segment.StatusAvailable, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.NewSegmentRepository(database).Create(ctx, segmentValue); err != nil {
		t.Fatal(err)
	}
	sensor := monitoring.Sensor{ID: "sensor-http", TenantID: "tenant-a", CorridorID: corridorValue.ID, SegmentID: segmentValue.ID, Code: "GAS-HTTP-01", Kind: monitoring.SensorGas, Unit: "ppm", WarningThreshold: 25, CriticalThreshold: 50, Status: monitoring.SensorActive, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.NewMonitoringRepository(database).RegisterSensor(ctx, sensor); err != nil {
		t.Fatal(err)
	}
	coordinator := application.NewCoordinator(database, clock.Fixed{Value: now}, &identity.Sequence{})
	return New(coordinator, slog.New(slog.NewTextHandler(io.Discard, nil))), database, sensor, now
}
