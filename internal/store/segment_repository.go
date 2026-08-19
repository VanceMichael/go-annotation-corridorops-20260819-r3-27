package store

import (
	"context"
	"corridorops/internal/domain/segment"
	"corridorops/internal/fault"
	"corridorops/internal/platform/page"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

type SegmentRepository struct{ db *Database }

func NewSegmentRepository(db *Database) *SegmentRepository { return &SegmentRepository{db: db} }

func (r *SegmentRepository) Create(ctx context.Context, value segment.Segment) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "segment.create", "encode record", err)
	}
	_, err = r.db.db.ExecContext(ctx, `INSERT INTO segments(id,tenant_id,data_json,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, value.ID, value.TenantID, data, value.Status, value.Version, utc(value.CreatedAt), utc(value.UpdatedAt))
	if err != nil {
		return fault.Wrap(fault.CodeConflict, "segment.create", "record already exists or violates a constraint", err)
	}
	return nil
}

func (r *SegmentRepository) Get(ctx context.Context, tenantID, id string) (segment.Segment, error) {
	var raw []byte
	if err := r.db.db.QueryRowContext(ctx, `SELECT data_json FROM segments WHERE tenant_id=? AND id=?`, tenantID, id).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return segment.Segment{}, fault.New(fault.CodeNotFound, "segment.get", "record was not found")
		}
		return segment.Segment{}, fault.Wrap(fault.CodeInternal, "segment.get", "query record", err)
	}
	var value segment.Segment
	if err := json.Unmarshal(raw, &value); err != nil {
		return segment.Segment{}, fault.Wrap(fault.CodeInternal, "segment.get", "decode record", err)
	}
	return value.Clone(), nil
}

func (r *SegmentRepository) Update(ctx context.Context, value segment.Segment, expectedVersion int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "segment.update", "encode record", err)
	}
	result, err := r.db.db.ExecContext(ctx, `UPDATE segments SET data_json=?,status=?,version=?,updated_at=? WHERE tenant_id=? AND id=? AND version=?`, data, value.Status, value.Version, utc(value.UpdatedAt), value.TenantID, value.ID, expectedVersion)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "segment.update", "update record", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "segment.update", "read update result", err)
	}
	if changed != 1 {
		return fault.New(fault.CodeConflict, "segment.update", "record version changed")
	}
	return nil
}

func (r *SegmentRepository) List(ctx context.Context, tenantID, status string, request page.Request) (page.Result[segment.Segment], error) {
	normalized, err := request.Normalize(map[string]bool{"updated_at": true, "created_at": true, "id": true}, "updated_at")
	if err != nil {
		return page.Result[segment.Segment]{}, err
	}
	where, args := "tenant_id=?", []any{tenantID}
	if status != "" {
		where += " AND status=?"
		args = append(args, status)
	}
	var total int
	if err := r.db.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM segments WHERE "+where, args...).Scan(&total); err != nil {
		return page.Result[segment.Segment]{}, err
	}
	direction := "ASC"
	if normalized.Desc {
		direction = "DESC"
	}
	args = append(args, normalized.Limit, normalized.Offset)
	rows, err := r.db.db.QueryContext(ctx, fmt.Sprintf("SELECT data_json FROM segments WHERE %s ORDER BY %s %s,id ASC LIMIT ? OFFSET ?", where, normalized.Sort, direction), args...)
	if err != nil {
		return page.Result[segment.Segment]{}, err
	}
	defer rows.Close()
	items := make([]segment.Segment, 0, normalized.Limit)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return page.Result[segment.Segment]{}, err
		}
		var value segment.Segment
		if err := json.Unmarshal(raw, &value); err != nil {
			return page.Result[segment.Segment]{}, err
		}
		items = append(items, value.Clone())
	}
	if err := rows.Err(); err != nil {
		return page.Result[segment.Segment]{}, err
	}
	return page.Result[segment.Segment]{Items: items, Total: total, Limit: normalized.Limit, Offset: normalized.Offset}, nil
}
