package migrations

var AuditLogMigration = Migration{
	ID:   3,
	Name: "003_audit_log",
	Up: `
		CREATE TABLE IF NOT EXISTS audit_logs (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT NOT NULL DEFAULT 0,
			action VARCHAR(20) NOT NULL,
			resource VARCHAR(100) NOT NULL,
			resource_id BIGINT NOT NULL DEFAULT 0,
			details TEXT NOT NULL DEFAULT '',
			ip_addr VARCHAR(45) NOT NULL DEFAULT '',
			user_agent TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		);

		CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
		CREATE INDEX idx_audit_logs_action ON audit_logs(action);
		CREATE INDEX idx_audit_logs_resource ON audit_logs(resource);
		CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);
	`,
	Down: `
		DROP TABLE IF EXISTS audit_logs;
	`,
}
