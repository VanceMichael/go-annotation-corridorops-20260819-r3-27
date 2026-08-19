package application

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"corridorops/internal/domain/corridor"
	"corridorops/internal/domain/monitoring"
	"corridorops/internal/domain/segment"
	"corridorops/internal/platform/clock"
	"corridorops/internal/platform/identity"
	"corridorops/internal/store"
)

func newRuntimeCoordinator(t *testing.T) (*Coordinator, *store.Database, monitoring.Sensor, time.Time) {
	t.Helper()
	ctx := context.Background()
	database, err := store.Open(ctx, filepath.Join(t.TempDir(), "runtime.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	now := time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)
	corridorValue := corridor.Corridor{ID: "corridor-runtime", TenantID: "tenant-a", Name: "Runtime Corridor", Timezone: "Asia/Shanghai", District: "east", LengthMeters: 1200, Status: corridor.StatusActive, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.NewCorridorRepository(database).Create(ctx, corridorValue); err != nil {
		t.Fatal(err)
	}
	segmentValue := segment.Segment{ID: "segment-runtime", TenantID: "tenant-a", CorridorID: corridorValue.ID, Code: "RT-01", RiskScore: 6000, LastServiceAt: now.AddDate(0, -1, 0), Status: segment.StatusAvailable, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.NewSegmentRepository(database).Create(ctx, segmentValue); err != nil {
		t.Fatal(err)
	}
	sensor := monitoring.Sensor{ID: "sensor-runtime", TenantID: "tenant-a", CorridorID: corridorValue.ID, SegmentID: segmentValue.ID, Code: "GAS-RT-01", Kind: monitoring.SensorGas, Unit: "ppm", WarningThreshold: 25, CriticalThreshold: 50, Status: monitoring.SensorActive, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.NewMonitoringRepository(database).RegisterSensor(ctx, sensor); err != nil {
		t.Fatal(err)
	}
	return NewCoordinator(database, clock.Fixed{Value: now}, &identity.Sequence{}), database, sensor, now
}
