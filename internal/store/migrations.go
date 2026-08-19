package store

import (
	"context"
	"database/sql"
	"fmt"
)

type migration struct {
	version    int
	statements []string
}

var migrations = []migration{
	{version: 1, statements: []string{
		`CREATE TABLE IF NOT EXISTS schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS corridors(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_corridors_tenant_status ON corridors(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS segments(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_segments_tenant_status ON segments(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS inspection_windows(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_inspection_windows_tenant_status ON inspection_windows(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS plans(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_plans_tenant_status ON plans(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS technicians(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_technicians_tenant_status ON technicians(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS certifications(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_certifications_tenant_status ON certifications(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS vehicles(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_vehicles_tenant_status ON vehicles(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS entry_permits(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_entry_permits_tenant_status ON entry_permits(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS interventions(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_interventions_tenant_status ON interventions(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS deployments(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_deployments_tenant_status ON deployments(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS evidence(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_evidence_tenant_status ON evidence(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS audit_events(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_events_tenant_status ON audit_events(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS outbox_jobs(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_outbox_jobs_tenant_status ON outbox_jobs(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS idempotency_records(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_idempotency_records_tenant_status ON idempotency_records(tenant_id,status,updated_at)`,
		`CREATE TABLE IF NOT EXISTS access_accessslots(id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, data_json TEXT NOT NULL, status TEXT NOT NULL, version INTEGER NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS idx_access_accessslots_tenant_status ON access_accessslots(tenant_id,status,updated_at)`,
	}},
	{version: 2, statements: []string{
		`CREATE TABLE IF NOT EXISTS entity_links(tenant_id TEXT NOT NULL, source_type TEXT NOT NULL, source_id TEXT NOT NULL, relation TEXT NOT NULL, target_type TEXT NOT NULL, target_id TEXT NOT NULL, created_at TEXT NOT NULL, PRIMARY KEY(tenant_id,source_type,source_id,relation,target_type,target_id))`,
		`CREATE INDEX IF NOT EXISTS idx_entity_links_target ON entity_links(tenant_id,target_type,target_id,relation)`,
		`CREATE TABLE IF NOT EXISTS workflow_locks(tenant_id TEXT NOT NULL, resource_type TEXT NOT NULL, resource_id TEXT NOT NULL, owner_id TEXT NOT NULL, expires_at TEXT NOT NULL, version INTEGER NOT NULL, PRIMARY KEY(tenant_id,resource_type,resource_id))`,
		`CREATE TABLE IF NOT EXISTS request_log(request_id TEXT PRIMARY KEY, tenant_id TEXT NOT NULL, method TEXT NOT NULL, path TEXT NOT NULL, outcome TEXT NOT NULL, created_at TEXT NOT NULL)`,
	}},
}

func (d *Database) Migrate(ctx context.Context) error {
	if _, err := d.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		return err
	}
	return d.WithTx(ctx, func(tx *sql.Tx) error {
		for _, m := range migrations {
			var count int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version=?`, m.version).Scan(&count); err != nil {
				return err
			}
			if count > 0 {
				continue
			}
			for _, statement := range m.statements {
				if _, err := tx.ExecContext(ctx, statement); err != nil {
					return fmt.Errorf("migration %d: %w", m.version, err)
				}
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(?,strftime('%Y-%m-%dT%H:%M:%fZ','now'))`, m.version); err != nil {
				return err
			}
		}
		return nil
	})
}
