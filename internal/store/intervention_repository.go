package store

import (
	"context"
	"corridorops/internal/domain/intervention"
	"corridorops/internal/fault"
	"corridorops/internal/platform/page"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

type InterventionRepository struct{ db *Database }

func NewInterventionRepository(db *Database) *InterventionRepository {
	return &InterventionRepository{db: db}
}

func (r *InterventionRepository) Create(ctx context.Context, value intervention.Intervention) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "intervention.create", "encode record", err)
	}
	_, err = r.db.db.ExecContext(ctx, `INSERT INTO interventions(id,tenant_id,data_json,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, value.ID, value.TenantID, data, value.Status, value.Version, utc(value.CreatedAt), utc(value.UpdatedAt))
	if err != nil {
		return fault.Wrap(fault.CodeConflict, "intervention.create", "record already exists or violates a constraint", err)
	}
	return nil
}

func (r *InterventionRepository) Get(ctx context.Context, tenantID, id string) (intervention.Intervention, error) {
	var raw []byte
	if err := r.db.db.QueryRowContext(ctx, `SELECT data_json FROM interventions WHERE tenant_id=? AND id=?`, tenantID, id).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return intervention.Intervention{}, fault.New(fault.CodeNotFound, "intervention.get", "record was not found")
		}
		return intervention.Intervention{}, fault.Wrap(fault.CodeInternal, "intervention.get", "query record", err)
	}
	var value intervention.Intervention
	if err := json.Unmarshal(raw, &value); err != nil {
		return intervention.Intervention{}, fault.Wrap(fault.CodeInternal, "intervention.get", "decode record", err)
	}
	return value.Clone(), nil
}

func (r *InterventionRepository) Update(ctx context.Context, value intervention.Intervention, expectedVersion int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "intervention.update", "encode record", err)
	}
	result, err := r.db.db.ExecContext(ctx, `UPDATE interventions SET data_json=?,status=?,version=?,updated_at=? WHERE tenant_id=? AND id=? AND version=?`, data, value.Status, value.Version, utc(value.UpdatedAt), value.TenantID, value.ID, expectedVersion)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "intervention.update", "update record", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "intervention.update", "read update result", err)
	}
	if changed != 1 {
		return fault.New(fault.CodeConflict, "intervention.update", "record version changed")
	}
	return nil
}

func (r *InterventionRepository) List(ctx context.Context, tenantID, status string, request page.Request) (page.Result[intervention.Intervention], error) {
	normalized, err := request.Normalize(map[string]bool{"updated_at": true, "created_at": true, "id": true}, "updated_at")
	if err != nil {
		return page.Result[intervention.Intervention]{}, err
	}
	where, args := "tenant_id=?", []any{tenantID}
	if status != "" {
		where += " AND status=?"
		args = append(args, status)
	}
	var total int
	if err := r.db.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM interventions WHERE "+where, args...).Scan(&total); err != nil {
		return page.Result[intervention.Intervention]{}, err
	}
	direction := "ASC"
	if normalized.Desc {
		direction = "DESC"
	}
	args = append(args, normalized.Limit, normalized.Offset)
	rows, err := r.db.db.QueryContext(ctx, fmt.Sprintf("SELECT data_json FROM interventions WHERE %s ORDER BY %s %s,id ASC LIMIT ? OFFSET ?", where, normalized.Sort, direction), args...)
	if err != nil {
		return page.Result[intervention.Intervention]{}, err
	}
	defer rows.Close()
	items := make([]intervention.Intervention, 0, normalized.Limit)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return page.Result[intervention.Intervention]{}, err
		}
		var value intervention.Intervention
		if err := json.Unmarshal(raw, &value); err != nil {
			return page.Result[intervention.Intervention]{}, err
		}
		items = append(items, value.Clone())
	}
	if err := rows.Err(); err != nil {
		return page.Result[intervention.Intervention]{}, err
	}
	return page.Result[intervention.Intervention]{Items: items, Total: total, Limit: normalized.Limit, Offset: normalized.Offset}, nil
}
