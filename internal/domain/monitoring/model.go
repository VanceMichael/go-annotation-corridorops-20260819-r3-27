package monitoring

import (
	"fmt"
	"strings"
	"time"

	"corridorops/internal/fault"
)

type SensorKind string

const (
	SensorGas         SensorKind = "gas"
	SensorWater       SensorKind = "water_level"
	SensorTemperature SensorKind = "temperature"
	SensorPower       SensorKind = "power"
)

func (kind SensorKind) Valid() bool {
	switch kind {
	case SensorGas, SensorWater, SensorTemperature, SensorPower:
		return true
	default:
		return false
	}
}

type SensorStatus string

const (
	SensorActive      SensorStatus = "active"
	SensorMaintenance SensorStatus = "maintenance"
	SensorRetired     SensorStatus = "retired"
)

type Sensor struct {
	ID                string       `json:"id"`
	TenantID          string       `json:"tenant_id"`
	CorridorID        string       `json:"corridor_id"`
	SegmentID         string       `json:"segment_id"`
	Code              string       `json:"code"`
	Kind              SensorKind   `json:"kind"`
	Unit              string       `json:"unit"`
	WarningThreshold  float64      `json:"warning_threshold"`
	CriticalThreshold float64      `json:"critical_threshold"`
	Status            SensorStatus `json:"status"`
	Version           int64        `json:"version"`
	CreatedAt         time.Time    `json:"created_at"`
	UpdatedAt         time.Time    `json:"updated_at"`
}

func (sensor Sensor) Validate() error {
	required := map[string]string{"id": sensor.ID, "tenant": sensor.TenantID, "corridor": sensor.CorridorID, "segment": sensor.SegmentID, "code": sensor.Code, "unit": sensor.Unit}
	for field, value := range required {
		if strings.TrimSpace(value) == "" {
			return fault.New(fault.CodeInvalid, "monitoring.sensor.validate", fmt.Sprintf("%s is required", field))
		}
	}
	if !sensor.Kind.Valid() {
		return fault.New(fault.CodeInvalid, "monitoring.sensor.validate", "sensor kind is invalid")
	}
	if sensor.WarningThreshold >= sensor.CriticalThreshold {
		return fault.New(fault.CodeInvalid, "monitoring.sensor.validate", "critical threshold must exceed warning threshold")
	}
	if sensor.Status != SensorActive && sensor.Status != SensorMaintenance && sensor.Status != SensorRetired {
		return fault.New(fault.CodeInvalid, "monitoring.sensor.validate", "sensor status is invalid")
	}
	if sensor.Version < 1 || sensor.CreatedAt.IsZero() || sensor.UpdatedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "monitoring.sensor.validate", "version and timestamps are required")
	}
	return nil
}

type Severity string

const (
	SeverityNormal   Severity = "normal"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

func (sensor Sensor) Classify(value float64) Severity {
	if value >= sensor.CriticalThreshold {
		return SeverityCritical
	}
	if value >= sensor.WarningThreshold {
		return SeverityWarning
	}
	return SeverityNormal
}

type Reading struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	SensorID   string    `json:"sensor_id"`
	Value      float64   `json:"value"`
	Severity   Severity  `json:"severity"`
	ObservedAt time.Time `json:"observed_at"`
	ReceivedAt time.Time `json:"received_at"`
}

func (reading Reading) Validate(now time.Time) error {
	if strings.TrimSpace(reading.ID) == "" || strings.TrimSpace(reading.TenantID) == "" || strings.TrimSpace(reading.SensorID) == "" {
		return fault.New(fault.CodeInvalid, "monitoring.reading.validate", "reading identity is required")
	}
	if reading.ObservedAt.IsZero() || reading.ReceivedAt.IsZero() {
		return fault.New(fault.CodeInvalid, "monitoring.reading.validate", "reading timestamps are required")
	}
	if reading.ObservedAt.After(now.Add(2 * time.Minute)) {
		return fault.New(fault.CodeInvalid, "monitoring.reading.validate", "observed time is too far in the future")
	}
	if reading.Severity != SeverityNormal && reading.Severity != SeverityWarning && reading.Severity != SeverityCritical {
		return fault.New(fault.CodeInvalid, "monitoring.reading.validate", "reading severity is invalid")
	}
	return nil
}

type AlarmStatus string

const (
	AlarmOpen             AlarmStatus = "open"
	AlarmDispatching      AlarmStatus = "dispatching"
	AlarmAcknowledged     AlarmStatus = "acknowledged"
	AlarmResolved         AlarmStatus = "resolved"
	AlarmPermanentFailure AlarmStatus = "permanent_failure"
)

type Alarm struct {
	ID          string      `json:"id"`
	TenantID    string      `json:"tenant_id"`
	ReadingID   string      `json:"reading_id"`
	SensorID    string      `json:"sensor_id"`
	Severity    Severity    `json:"severity"`
	Status      AlarmStatus `json:"status"`
	Attempts    int         `json:"attempts"`
	AvailableAt time.Time   `json:"available_at"`
	LastError   string      `json:"last_error"`
	Version     int64       `json:"version"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

func (alarm Alarm) Validate() error {
	if strings.TrimSpace(alarm.ID) == "" || strings.TrimSpace(alarm.TenantID) == "" || strings.TrimSpace(alarm.ReadingID) == "" || strings.TrimSpace(alarm.SensorID) == "" {
		return fault.New(fault.CodeInvalid, "monitoring.alarm.validate", "alarm identity is required")
	}
	if alarm.Severity == SeverityNormal {
		return fault.New(fault.CodeInvalid, "monitoring.alarm.validate", "normal readings cannot create alarms")
	}
	if alarm.Version < 1 || alarm.CreatedAt.IsZero() || alarm.UpdatedAt.IsZero() || alarm.AvailableAt.IsZero() {
		return fault.New(fault.CodeInvalid, "monitoring.alarm.validate", "alarm lifecycle fields are required")
	}
	return nil
}

func (alarm Alarm) Claim(now time.Time, lease time.Duration) (Alarm, error) {
	alarm.Status = AlarmDispatching
	alarm.AvailableAt = now.UTC().Add(lease)
	alarm.Version++
	alarm.UpdatedAt = now.UTC()
	return alarm, alarm.Validate()
}
