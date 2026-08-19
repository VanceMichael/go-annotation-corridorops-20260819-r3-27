package httpapi

import (
	"net/http"

	"corridorops/internal/application"
)

func (server *Server) telemetry(w http.ResponseWriter, r *http.Request) {
	var input application.TelemetryInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, r, err)
		return
	}
	tenantID := tenantFrom(r)
	if err := input.BindTenant(tenantID); err != nil {
		writeError(w, r, err)
		return
	}
	if input.RequestID == "" {
		input.RequestID = requestIDFrom(r)
	}
	result, err := server.coordinator.RecordTelemetry(r.Context(), input)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (server *Server) monitoringOverview(w http.ResponseWriter, r *http.Request) {
	result, err := server.coordinator.MonitoringOverview(r.Context(), tenantFrom(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
