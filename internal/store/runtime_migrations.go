package store

func init() {
	migrations = append(migrations, migration{version: 4, statements: []string{
		`CREATE TABLE IF NOT EXISTS decision_results(request_id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,rule TEXT NOT NULL,result_json TEXT NOT NULL,audit_id TEXT NOT NULL,outbox_id TEXT NOT NULL,created_at TEXT NOT NULL,FOREIGN KEY(audit_id) REFERENCES audit_events(id))`,
		`CREATE INDEX IF NOT EXISTS idx_decision_results_tenant ON decision_results(tenant_id,created_at,request_id)`,
	}})
}
