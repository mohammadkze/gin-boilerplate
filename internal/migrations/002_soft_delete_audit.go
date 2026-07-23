package migrations

var SoftDeleteAuditMigration = Migration{
	ID:   2,
	Name: "002_soft_delete_audit",
	Up: `
		ALTER TABLE "user" ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP NULL;
		ALTER TABLE "user" ADD COLUMN IF NOT EXISTS created_by BIGINT DEFAULT 0;
		ALTER TABLE "user" ADD COLUMN IF NOT EXISTS updated_by BIGINT DEFAULT 0;

		ALTER TABLE article ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMP NULL;
		ALTER TABLE article ADD COLUMN IF NOT EXISTS created_by BIGINT DEFAULT 0;
		ALTER TABLE article ADD COLUMN IF NOT EXISTS updated_by BIGINT DEFAULT 0;

		CREATE INDEX idx_user_deleted_at ON "user"(deleted_at);
		CREATE INDEX idx_article_deleted_at ON article(deleted_at);

		CREATE OR REPLACE FUNCTION update_updated_at_column()
		RETURNS TRIGGER AS $$
		BEGIN
			NEW.updated_at = NOW();
			RETURN NEW;
		END;
		$$ language 'plpgsql';

		CREATE TRIGGER update_user_updated_at BEFORE UPDATE ON "user"
			FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

		CREATE TRIGGER update_article_updated_at BEFORE UPDATE ON article
			FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
	`,
	Down: `
		DROP TRIGGER IF EXISTS update_article_updated_at ON article;
		DROP TRIGGER IF EXISTS update_user_updated_at ON "user";
		DROP FUNCTION IF EXISTS update_updated_at_column();

		ALTER TABLE article DROP COLUMN IF EXISTS deleted_at;
		ALTER TABLE article DROP COLUMN IF EXISTS created_by;
		ALTER TABLE article DROP COLUMN IF EXISTS updated_by;

		ALTER TABLE "user" DROP COLUMN IF EXISTS deleted_at;
		ALTER TABLE "user" DROP COLUMN IF EXISTS created_by;
		ALTER TABLE "user" DROP COLUMN IF EXISTS updated_by;
	`,
}
