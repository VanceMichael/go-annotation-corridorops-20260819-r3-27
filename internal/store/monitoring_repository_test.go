package store

import (
	"context"
	"testing"
	"time"

	"corridorops/internal/domain/corridor"
	"corridorops/internal/domain/monitoring"
	"corridorops/internal/domain/segment"
)

func seedMonitoringTopology(t *testing.T, db *Database, now time.Time) monitoring.Sensor {
	t.Helper()
	ctx := context.Background()
	c := corridor.Corridor{ID: "corridor-monitor", TenantID: "tenant-a", Name: "East River", Timezone: "Asia/Shanghai", District: "east", LengthMeters: 5000, Status: corridor.StatusActive, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := NewCorridorRepository(db).Create(ctx, c); err != nil {
		t.Fatal(err)
	}
	s := segment.Segment{ID: "segment-monitor", TenantID: "tenant-a", CorridorID: c.ID, Code: "E-01", RiskScore: 4, LastServiceAt: now.AddDate(0, -1, 0), Status: segment.StatusAvailable, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := NewSegmentRepository(db).Create(ctx, s); err != nil {
		t.Fatal(err)
	}
	sensor := monitoring.Sensor{ID: "sensor-monitor", TenantID: "tenant-a", CorridorID: c.ID, SegmentID: s.ID, Code: "GAS-E-01", Kind: monitoring.SensorGas, Unit: "ppm", WarningThreshold: 25, CriticalThreshold: 50, Status: monitoring.SensorActive, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := NewMonitoringRepository(db).RegisterSensor(ctx, sensor); err != nil {
		t.Fatal(err)
	}
	return sensor
}

func TestRecordReadingAtomicallyCreatesAlarmAndAudit(t *testing.T) {
	db := newTestDatabase(t)
	repo := NewMonitoringRepository(db)
	ctx := context.Background()
	now := time.Date(2026, 8, 18, 6, 0, 0, 0, time.UTC)
	sensor := seedMonitoringTopology(t, db, now)
	reading := monitoring.Reading{ID: "reading-critical", TenantID: sensor.TenantID, SensorID: sensor.ID, Value: 55, Severity: monitoring.SeverityCritical, ObservedAt: now, ReceivedAt: now}
	alarm := &monitoring.Alarm{ID: "alarm-critical", TenantID: sensor.TenantID, ReadingID: reading.ID, SensorID: sensor.ID, Severity: reading.Severity, Status: monitoring.AlarmOpen, AvailableAt: now, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := repo.RecordReading(ctx, "request-1", reading, alarm); err != nil {
		t.Fatal(err)
	}
	counts, err := repo.Counts(ctx, sensor.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]int{"sensors": 1, "readings": 1, "alarms": 1, "audit": 1} {
		if counts[key] != want {
			t.Fatalf("%s=%d want %d", key, counts[key], want)
		}
	}
	if err := repo.RecordReading(ctx, "request-2", reading, alarm); err == nil {
		t.Fatal("expected duplicate reading conflict")
	}
	counts, _ = repo.Counts(ctx, sensor.TenantID)
	if counts["readings"] != 1 || counts["alarms"] != 1 || counts["audit"] != 1 {
		t.Fatalf("partial write escaped rollback: %+v", counts)
	}
}

func TestMonitoringStateSurvivesRestart(t *testing.T) {
	path := t.TempDir() + "/corridorops.db"
	now := time.Date(2026, 8, 18, 6, 0, 0, 0, time.UTC)
	ctx := context.Background()
	first, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	sensor := seedMonitoringTopology(t, first, now)
	first.Close()
	second, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	got, err := NewMonitoringRepository(second).Sensor(ctx, sensor.TenantID, sensor.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Code != sensor.Code {
		t.Fatalf("got %s want %s", got.Code, sensor.Code)
	}
}
