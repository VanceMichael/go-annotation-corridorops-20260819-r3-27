package store

import (
	"context"
	"corridorops/internal/domain/deployment"
	"corridorops/internal/fault"
	"corridorops/internal/platform/page"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

type DeploymentRepository struct{ db *Database }

func NewDeploymentRepository(db *Database) *DeploymentRepository {
	return &DeploymentRepository{db: db}
}

func (r *DeploymentRepository) Create(ctx context.Context, value deployment.Deployment) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "deployment.create", "encode record", err)
	}
	_, err = r.db.db.ExecContext(ctx, `INSERT INTO deployments(id,tenant_id,data_json,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, value.ID, value.TenantID, data, value.Status, value.Version, utc(value.CreatedAt), utc(value.UpdatedAt))
	if err != nil {
		return fault.Wrap(fault.CodeConflict, "deployment.create", "record already exists or violates a constraint", err)
	}
	return nil
}

func (r *DeploymentRepository) Get(ctx context.Context, tenantID, id string) (deployment.Deployment, error) {
	var raw []byte
	if err := r.db.db.QueryRowContext(ctx, `SELECT data_json FROM deployments WHERE tenant_id=? AND id=?`, tenantID, id).Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return deployment.Deployment{}, fault.New(fault.CodeNotFound, "deployment.get", "record was not found")
		}
		return deployment.Deployment{}, fault.Wrap(fault.CodeInternal, "deployment.get", "query record", err)
	}
	var value deployment.Deployment
	if err := json.Unmarshal(raw, &value); err != nil {
		return deployment.Deployment{}, fault.Wrap(fault.CodeInternal, "deployment.get", "decode record", err)
	}
	return value.Clone(), nil
}

func (r *DeploymentRepository) Update(ctx context.Context, value deployment.Deployment, expectedVersion int64) error {
	if err := value.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "deployment.update", "encode record", err)
	}
	result, err := r.db.db.ExecContext(ctx, `UPDATE deployments SET data_json=?,status=?,version=?,updated_at=? WHERE tenant_id=? AND id=? AND version=?`, data, value.Status, value.Version, utc(value.UpdatedAt), value.TenantID, value.ID, expectedVersion)
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "deployment.update", "update record", err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fault.Wrap(fault.CodeInternal, "deployment.update", "read update result", err)
	}
	if changed != 1 {
		return fault.New(fault.CodeConflict, "deployment.update", "record version changed")
	}
	return nil
}

func (r *DeploymentRepository) List(ctx context.Context, tenantID, status string, request page.Request) (page.Result[deployment.Deployment], error) {
	normalized, err := request.Normalize(map[string]bool{"updated_at": true, "created_at": true, "id": true}, "updated_at")
	if err != nil {
		return page.Result[deployment.Deployment]{}, err
	}
	where, args := "tenant_id=?", []any{tenantID}
	if status != "" {
		where += " AND status=?"
		args = append(args, status)
	}
	var total int
	if err := r.db.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM deployments WHERE "+where, args...).Scan(&total); err != nil {
		return page.Result[deployment.Deployment]{}, err
	}
	direction := "ASC"
	if normalized.Desc {
		direction = "DESC"
	}
	args = append(args, normalized.Limit, normalized.Offset)
	rows, err := r.db.db.QueryContext(ctx, fmt.Sprintf("SELECT data_json FROM deployments WHERE %s ORDER BY %s %s,id ASC LIMIT ? OFFSET ?", where, normalized.Sort, direction), args...)
	if err != nil {
		return page.Result[deployment.Deployment]{}, err
	}
	defer rows.Close()
	items := make([]deployment.Deployment, 0, normalized.Limit)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return page.Result[deployment.Deployment]{}, err
		}
		var value deployment.Deployment
		if err := json.Unmarshal(raw, &value); err != nil {
			return page.Result[deployment.Deployment]{}, err
		}
		items = append(items, value.Clone())
	}
	if err := rows.Err(); err != nil {
		return page.Result[deployment.Deployment]{}, err
	}
	return page.NewResult(items, total, normalized), nil
}
