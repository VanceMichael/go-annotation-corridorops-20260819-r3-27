package store

import (
	"context"
	"corridorops/internal/domain/technician"
	"corridorops/internal/fault"
	"corridorops/internal/platform/page"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

type MemberRepository struct{ db *Database }

func NewMemberRepository(db *Database) *MemberRepository { return &MemberRepository{db: db} }

func (r *MemberRepository) Create(ctx context.Context, value technician.Member) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "technician.create", "encode record", err)
	}
	_, err = r.db.db.ExecContext(ctx, `INSERT INTO technicians(id,tenant_id,data_json,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, value.ID, value.TenantID, data, value.Status, value.Version, utc(value.CreatedAt), utc(value.UpdatedAt))
	if err != nil {
		return fault.Wrap(fault.CodeConflict, "technician.create", "record already exists or violates a constraint", err)
	}
	return nil
}

func (r *MemberRepository) Get(ctx context.Context, tenantID, id string) (technician.Member, error) {
	var raw []byte
	if err := r.db.db.QueryRowContext(ctx, `SELECT data_json FROM technicians WHERE tenant_id=? AND id=?`, tenantID, id).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return technician.Member{}, fault.New(fault.CodeNotFound, "technician.get", "record was not found")
		}
		return technician.Member{}, fault.Wrap(fault.CodeInternal, "technician.get", "query record", err)
	}
	var value technician.Member
	if err := json.Unmarshal(raw, &value); err != nil {
		return technician.Member{}, fault.Wrap(fault.CodeInternal, "technician.get", "decode record", err)
	}
	return value.Clone(), nil
}

func (r *MemberRepository) Update(ctx context.Context, value technician.Member, expectedVersion int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "technician.update", "encode record", err)
	}
	result, err := r.db.db.ExecContext(ctx, `UPDATE technicians SET data_json=?,status=?,version=?,updated_at=? WHERE tenant_id=? AND id=? AND version=?`, data, value.Status, value.Version, utc(value.UpdatedAt), value.TenantID, value.ID, expectedVersion)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "technician.update", "update record", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "technician.update", "read update result", err)
	}
	if changed != 1 {
		return fault.New(fault.CodeConflict, "technician.update", "record version changed")
	}
	return nil
}

func (r *MemberRepository) List(ctx context.Context, tenantID, status string, request page.Request) (page.Result[technician.Member], error) {
	normalized, err := request.Normalize(map[string]bool{"updated_at": true, "created_at": true, "id": true}, "updated_at")
	if err != nil {
		return page.Result[technician.Member]{}, err
	}
	where, args := "tenant_id=?", []any{tenantID}
	if status != "" {
		where += " AND status=?"
		args = append(args, status)
	}
	var total int
	if err := r.db.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM technicians WHERE "+where, args...).Scan(&total); err != nil {
		return page.Result[technician.Member]{}, err
	}
	direction := "ASC"
	if normalized.Desc {
		direction = "DESC"
	}
	args = append(args, normalized.Limit, normalized.Offset)
	rows, err := r.db.db.QueryContext(ctx, fmt.Sprintf("SELECT data_json FROM technicians WHERE %s ORDER BY %s %s,id ASC LIMIT ? OFFSET ?", where, normalized.Sort, direction), args...)
	if err != nil {
		return page.Result[technician.Member]{}, err
	}
	defer rows.Close()
	items := make([]technician.Member, 0, normalized.Limit)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return page.Result[technician.Member]{}, err
		}
		var value technician.Member
		if err := json.Unmarshal(raw, &value); err != nil {
			return page.Result[technician.Member]{}, err
		}
		items = append(items, value.Clone())
	}
	if err := rows.Err(); err != nil {
		return page.Result[technician.Member]{}, err
	}
	return page.Result[technician.Member]{Items: items, Total: total, Limit: normalized.Limit, Offset: normalized.Offset}, nil
}
