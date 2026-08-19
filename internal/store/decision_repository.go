package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"corridorops/internal/domain/audit"
	"corridorops/internal/domain/outbox"
	"corridorops/internal/fault"
)

type DecisionPersistence struct {
	TenantID  string
	RequestID string
	Rule      string
	Outcome   string
	Result    json.RawMessage
	Audit     audit.Event
	Outbox    *outbox.Job
}

type StoredDecision struct {
	Rule     string
	Result   json.RawMessage
	AuditID  string
	OutboxID string
}

type DecisionRepository struct{ db *Database }

func NewDecisionRepository(db *Database) *DecisionRepository {
	return &DecisionRepository{db: db}
}

func (repository *DecisionRepository) Find(ctx context.Context, tenantID, requestID string) (StoredDecision, bool, error) {
	var result StoredDecision
	err := repository.db.db.QueryRowContext(ctx, `SELECT rule,result_json,audit_id,outbox_id FROM decision_results WHERE tenant_id=? AND request_id=?`, tenantID, requestID).Scan(&result.Rule, &result.Result, &result.AuditID, &result.OutboxID)
	if errors.Is(err, sql.ErrNoRows) {
		return StoredDecision{}, false, nil
	}
	if err != nil {
		return StoredDecision{}, false, fault.Wrap(fault.CodeInternal, "decision.find", "query decision replay", err)
	}
	return result, true, nil
}

func (repository *DecisionRepository) Persist(ctx context.Context, record DecisionPersistence) error {
	return repository.db.WithTx(ctx, func(tx *sql.Tx) error {
		auditRaw, err := json.Marshal(record.Audit)
		if err != nil {
			return fault.Wrap(fault.CodeInternal, "decision.persist", "encode audit", err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO audit_events(id,tenant_id,data_json,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, record.Audit.ID, record.Audit.TenantID, auditRaw, record.Audit.Status, record.Audit.Version, utc(record.Audit.CreatedAt), utc(record.Audit.UpdatedAt)); err != nil {
			return fmt.Errorf("write audit: %w", err)
		}
		outboxID := ""
		if record.Outbox != nil {
			outboxID = record.Outbox.ID
			payload, err := json.Marshal(record.Outbox)
			if err != nil {
				return fault.Wrap(fault.CodeInternal, "decision.persist", "encode outbox", err)
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO outbox_jobs(id,tenant_id,data_json,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, record.Outbox.ID, record.Outbox.TenantID, payload, record.Outbox.Status, record.Outbox.Version, utc(record.Outbox.CreatedAt), utc(record.Outbox.UpdatedAt)); err != nil {
				return fmt.Errorf("write outbox: %w", err)
			}
		}
		now := time.Now().UTC()
		if _, err := tx.ExecContext(ctx, `INSERT INTO request_log(request_id,tenant_id,method,path,outcome,created_at) VALUES(?,?,?,?,?,?)`, record.RequestID, record.TenantID, "POST", "/api/decisions", record.Outcome, utc(now)); err != nil {
			return fmt.Errorf("write request log: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO decision_results(request_id,tenant_id,rule,result_json,audit_id,outbox_id,created_at) VALUES(?,?,?,?,?,?,?)`, record.RequestID, record.TenantID, record.Rule, record.Result, record.Audit.ID, outboxID, utc(now)); err != nil {
			return fmt.Errorf("write decision result: %w", err)
		}
		return nil
	})
}
