package store

import (
	"context"
	"corridorops/internal/domain/corridor"
	"corridorops/internal/fault"
	"corridorops/internal/platform/page"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

type CorridorRepository struct{ db *Database }

func NewCorridorRepository(db *Database) *CorridorRepository { return &CorridorRepository{db: db} }

func (r *CorridorRepository) Create(ctx context.Context, value corridor.Corridor) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "corridor.create", "encode record", err)
	}
	_, err = r.db.db.ExecContext(ctx, `INSERT INTO corridors(id,tenant_id,data_json,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, value.ID, value.TenantID, data, value.Status, value.Version, utc(value.CreatedAt), utc(value.UpdatedAt))
	if err != nil {
		return fault.Wrap(fault.CodeConflict, "corridor.create", "record already exists or violates a constraint", err)
	}
	return nil
}

func (r *CorridorRepository) Get(ctx context.Context, tenantID, id string) (corridor.Corridor, error) {
	var raw []byte
	if err := r.db.db.QueryRowContext(ctx, `SELECT data_json FROM corridors WHERE tenant_id=? AND id=?`, tenantID, id).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return corridor.Corridor{}, fault.New(fault.CodeNotFound, "corridor.get", "record was not found")
		}
		return corridor.Corridor{}, fault.Wrap(fault.CodeInternal, "corridor.get", "query record", err)
	}
	var value corridor.Corridor
	if err := json.Unmarshal(raw, &value); err != nil {
		return corridor.Corridor{}, fault.Wrap(fault.CodeInternal, "corridor.get", "decode record", err)
	}
	return value.Clone(), nil
}

func (r *CorridorRepository) Update(ctx context.Context, value corridor.Corridor, expectedVersion int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "corridor.update", "encode record", err)
	}
	result, err := r.db.db.ExecContext(ctx, `UPDATE corridors SET data_json=?,status=?,version=?,updated_at=? WHERE tenant_id=? AND id=? AND version=?`, data, value.Status, value.Version, utc(value.UpdatedAt), value.TenantID, value.ID, expectedVersion)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "corridor.update", "update record", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "corridor.update", "read update result", err)
	}
	if changed != 1 {
		return fault.New(fault.CodeConflict, "corridor.update", "record version changed")
	}
	return nil
}

func (r *CorridorRepository) List(ctx context.Context, tenantID, status string, request page.Request) (page.Result[corridor.Corridor], error) {
	normalized, err := request.Normalize(map[string]bool{"updated_at": true, "created_at": true, "id": true}, "updated_at")
	if err != nil {
		return page.Result[corridor.Corridor]{}, err
	}
	where, args := "tenant_id=?", []any{tenantID}
	if status != "" {
		where += " AND status=?"
		args = append(args, status)
	}
	var total int
	if err := r.db.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM corridors WHERE "+where, args...).Scan(&total); err != nil {
		return page.Result[corridor.Corridor]{}, err
	}
	direction := "ASC"
	if normalized.Desc {
		direction = "DESC"
	}
	args = append(args, normalized.Limit, normalized.Offset)
	rows, err := r.db.db.QueryContext(ctx, fmt.Sprintf("SELECT data_json FROM corridors WHERE %s ORDER BY %s %s,id ASC LIMIT ? OFFSET ?", where, normalized.Sort, direction), args...)
	if err != nil {
		return page.Result[corridor.Corridor]{}, err
	}
	defer rows.Close()
	items := make([]corridor.Corridor, 0, normalized.Limit)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return page.Result[corridor.Corridor]{}, err
		}
		var value corridor.Corridor
		if err := json.Unmarshal(raw, &value); err != nil {
			return page.Result[corridor.Corridor]{}, err
		}
		items = append(items, value.Clone())
	}
	if err := rows.Err(); err != nil {
		return page.Result[corridor.Corridor]{}, err
	}
	return page.Result[corridor.Corridor]{Items: items, Total: total, Limit: normalized.Limit, Offset: normalized.Offset}, nil
}
