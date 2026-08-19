package store

import (
	"context"
	"corridorops/internal/domain/certification"
	"corridorops/internal/fault"
	"corridorops/internal/platform/page"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

type CertificationRepository struct{ db *Database }

func NewCertificationRepository(db *Database) *CertificationRepository {
	return &CertificationRepository{db: db}
}

func (r *CertificationRepository) Create(ctx context.Context, value certification.Certification) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "certification.create", "encode record", err)
	}
	_, err = r.db.db.ExecContext(ctx, `INSERT INTO certifications(id,tenant_id,data_json,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, value.ID, value.TenantID, data, value.Status, value.Version, utc(value.CreatedAt), utc(value.UpdatedAt))
	if err != nil {
		return fault.Wrap(fault.CodeConflict, "certification.create", "record already exists or violates a constraint", err)
	}
	return nil
}

func (r *CertificationRepository) Get(ctx context.Context, tenantID, id string) (certification.Certification, error) {
	var raw []byte
	if err := r.db.db.QueryRowContext(ctx, `SELECT data_json FROM certifications WHERE tenant_id=? AND id=?`, tenantID, id).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return certification.Certification{}, fault.New(fault.CodeNotFound, "certification.get", "record was not found")
		}
		return certification.Certification{}, fault.Wrap(fault.CodeInternal, "certification.get", "query record", err)
	}
	var value certification.Certification
	if err := json.Unmarshal(raw, &value); err != nil {
		return certification.Certification{}, fault.Wrap(fault.CodeInternal, "certification.get", "decode record", err)
	}
	return value.Clone(), nil
}

func (r *CertificationRepository) Update(ctx context.Context, value certification.Certification, expectedVersion int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "certification.update", "encode record", err)
	}
	result, err := r.db.db.ExecContext(ctx, `UPDATE certifications SET data_json=?,status=?,version=?,updated_at=? WHERE tenant_id=? AND id=? AND version=?`, data, value.Status, value.Version, utc(value.UpdatedAt), value.TenantID, value.ID, expectedVersion)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "certification.update", "update record", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "certification.update", "read update result", err)
	}
	if changed != 1 {
		return fault.New(fault.CodeConflict, "certification.update", "record version changed")
	}
	return nil
}

func (r *CertificationRepository) List(ctx context.Context, tenantID, status string, request page.Request) (page.Result[certification.Certification], error) {
	normalized, err := request.Normalize(map[string]bool{"updated_at": true, "created_at": true, "id": true}, "updated_at")
	if err != nil {
		return page.Result[certification.Certification]{}, err
	}
	where, args := "tenant_id=?", []any{tenantID}
	if status != "" {
		where += " AND status=?"
		args = append(args, status)
	}
	var total int
	if err := r.db.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM certifications WHERE "+where, args...).Scan(&total); err != nil {
		return page.Result[certification.Certification]{}, err
	}
	direction := "ASC"
	if normalized.Desc {
		direction = "DESC"
	}
	args = append(args, normalized.Limit, normalized.Offset)
	rows, err := r.db.db.QueryContext(ctx, fmt.Sprintf("SELECT data_json FROM certifications WHERE %s ORDER BY %s %s,id ASC LIMIT ? OFFSET ?", where, normalized.Sort, direction), args...)
	if err != nil {
		return page.Result[certification.Certification]{}, err
	}
	defer rows.Close()
	items := make([]certification.Certification, 0, normalized.Limit)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return page.Result[certification.Certification]{}, err
		}
		var value certification.Certification
		if err := json.Unmarshal(raw, &value); err != nil {
			return page.Result[certification.Certification]{}, err
		}
		items = append(items, value.Clone())
	}
	if err := rows.Err(); err != nil {
		return page.Result[certification.Certification]{}, err
	}
	return page.Result[certification.Certification]{Items: items, Total: total, Limit: normalized.Limit, Offset: normalized.Offset}, nil
}
