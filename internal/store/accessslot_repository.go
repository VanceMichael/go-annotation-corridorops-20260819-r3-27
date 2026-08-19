package store

import (
	"context"
	"corridorops/internal/domain/accessslot"
	"corridorops/internal/fault"
	"corridorops/internal/platform/page"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

type AccessSlotRepository struct{ db *Database }

func NewAccessSlotRepository(db *Database) *AccessSlotRepository {
	return &AccessSlotRepository{db: db}
}

func (r *AccessSlotRepository) Create(ctx context.Context, value accessslot.AccessSlot) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "accessslot.create", "encode record", err)
	}
	_, err = r.db.db.ExecContext(ctx, `INSERT INTO access_accessslots(id,tenant_id,data_json,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, value.ID, value.TenantID, data, value.Status, value.Version, utc(value.CreatedAt), utc(value.UpdatedAt))
	if err != nil {
		return fault.Wrap(fault.CodeConflict, "accessslot.create", "record already exists or violates a constraint", err)
	}
	return nil
}

func (r *AccessSlotRepository) Get(ctx context.Context, tenantID, id string) (accessslot.AccessSlot, error) {
	var raw []byte
	if err := r.db.db.QueryRowContext(ctx, `SELECT data_json FROM access_accessslots WHERE tenant_id=? AND id=?`, tenantID, id).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return accessslot.AccessSlot{}, fault.New(fault.CodeNotFound, "accessslot.get", "record was not found")
		}
		return accessslot.AccessSlot{}, fault.Wrap(fault.CodeInternal, "accessslot.get", "query record", err)
	}
	var value accessslot.AccessSlot
	if err := json.Unmarshal(raw, &value); err != nil {
		return accessslot.AccessSlot{}, fault.Wrap(fault.CodeInternal, "accessslot.get", "decode record", err)
	}
	return value.Clone(), nil
}

func (r *AccessSlotRepository) Update(ctx context.Context, value accessslot.AccessSlot, expectedVersion int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "accessslot.update", "encode record", err)
	}
	result, err := r.db.db.ExecContext(ctx, `UPDATE access_accessslots SET data_json=?,status=?,version=?,updated_at=? WHERE tenant_id=? AND id=? AND version=?`, data, value.Status, value.Version, utc(value.UpdatedAt), value.TenantID, value.ID, expectedVersion)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "accessslot.update", "update record", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "accessslot.update", "read update result", err)
	}
	if changed != 1 {
		return fault.New(fault.CodeConflict, "accessslot.update", "record version changed")
	}
	return nil
}

func (r *AccessSlotRepository) List(ctx context.Context, tenantID, status string, request page.Request) (page.Result[accessslot.AccessSlot], error) {
	normalized, err := request.Normalize(map[string]bool{"updated_at": true, "created_at": true, "id": true}, "updated_at")
	if err != nil {
		return page.Result[accessslot.AccessSlot]{}, err
	}
	where, args := "tenant_id=?", []any{tenantID}
	if status != "" {
		where += " AND status=?"
		args = append(args, status)
	}
	var total int
	if err := r.db.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM access_accessslots WHERE "+where, args...).Scan(&total); err != nil {
		return page.Result[accessslot.AccessSlot]{}, err
	}
	direction := "ASC"
	if normalized.Desc {
		direction = "DESC"
	}
	args = append(args, normalized.Limit, normalized.Offset)
	rows, err := r.db.db.QueryContext(ctx, fmt.Sprintf("SELECT data_json FROM access_accessslots WHERE %s ORDER BY %s %s,id ASC LIMIT ? OFFSET ?", where, normalized.Sort, direction), args...)
	if err != nil {
		return page.Result[accessslot.AccessSlot]{}, err
	}
	defer rows.Close()
	items := make([]accessslot.AccessSlot, 0, normalized.Limit)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return page.Result[accessslot.AccessSlot]{}, err
		}
		var value accessslot.AccessSlot
		if err := json.Unmarshal(raw, &value); err != nil {
			return page.Result[accessslot.AccessSlot]{}, err
		}
		items = append(items, value.Clone())
	}
	if err := rows.Err(); err != nil {
		return page.Result[accessslot.AccessSlot]{}, err
	}
	return page.Result[accessslot.AccessSlot]{Items: items, Total: total, Limit: normalized.Limit, Offset: normalized.Offset}, nil
}
