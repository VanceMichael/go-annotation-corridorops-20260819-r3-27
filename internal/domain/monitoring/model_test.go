package monitoring

import (
	"testing"
	"time"
)

func validSensor(now time.Time) Sensor {
	return Sensor{ID: "sensor-1", TenantID: "tenant-a", CorridorID: "corridor-1", SegmentID: "segment-1", Code: "GAS-E1", Kind: SensorGas, Unit: "ppm", WarningThreshold: 25, CriticalThreshold: 50, Status: SensorActive, Version: 1, CreatedAt: now, UpdatedAt: now}
}

func TestSensorValidationAndSeverity(t *testing.T) {
	now := time.Date(2026, 8, 18, 6, 0, 0, 0, time.UTC)
	sensor := validSensor(now)
	if err := sensor.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	cases := []struct {
		value float64
		want  Severity
	}{{10, SeverityNormal}, {25, SeverityWarning}, {49.9, SeverityWarning}, {50, SeverityCritical}}
	for _, item := range cases {
		if got := sensor.Classify(item.value); got != item.want {
			t.Fatalf("value %v: got %s want %s", item.value, got, item.want)
		}
	}
	sensor.CriticalThreshold = sensor.WarningThreshold
	if err := sensor.Validate(); err == nil {
		t.Fatal("expected threshold validation failure")
	}
}

func TestReadingRejectsFutureObservation(t *testing.T) {
	now := time.Date(2026, 8, 18, 6, 0, 0, 0, time.UTC)
	reading := Reading{ID: "reading-1", TenantID: "tenant-a", SensorID: "sensor-1", Value: 30, Severity: SeverityWarning, ObservedAt: now.Add(3 * time.Minute), ReceivedAt: now}
	if err := reading.Validate(now); err == nil {
		t.Fatal("expected future observation rejection")
	}
	reading.ObservedAt = now.Add(time.Minute)
	if err := reading.Validate(now); err != nil {
		t.Fatalf("valid reading: %v", err)
	}
}
