package migrations

var InitialMigration = Migration{
	ID:   1,
	Name: "001_initial",
	Up: `
		CREATE TABLE IF NOT EXISTS "user" (
			id BIGSERIAL PRIMARY KEY,
			email VARCHAR(255) NOT NULL UNIQUE,
			password VARCHAR(255) NOT NULL,
			name VARCHAR(255) NOT NULL,
			created_at BIGINT DEFAULT EXTRACT(EPOCH FROM NOW()),
			updated_at BIGINT DEFAULT EXTRACT(EPOCH FROM NOW())
		);

		CREATE TABLE IF NOT EXISTS article (
			id BIGSERIAL PRIMARY KEY,
			user_id BIGINT NOT NULL REFERENCES "user"(id) ON DELETE CASCADE,
			title VARCHAR(255) NOT NULL,
			content TEXT NOT NULL,
			created_at BIGINT DEFAULT EXTRACT(EPOCH FROM NOW()),
			updated_at BIGINT DEFAULT EXTRACT(EPOCH FROM NOW())
		);

		CREATE TABLE IF NOT EXISTS roles (
			id BIGSERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL UNIQUE,
			description TEXT
		);

		CREATE TABLE IF NOT EXISTS permissions (
			id BIGSERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL UNIQUE,
			description TEXT
		);

		CREATE TABLE IF NOT EXISTS user_roles (
			user_id BIGINT NOT NULL REFERENCES "user"(id) ON DELETE CASCADE,
			role_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
			PRIMARY KEY (user_id, role_id)
		);

		CREATE TABLE IF NOT EXISTS role_permissions (
			role_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
			permission_id BIGINT NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
			PRIMARY KEY (role_id, permission_id)
		);

		CREATE INDEX idx_article_user_id ON article(user_id);
		CREATE INDEX idx_user_roles_user_id ON user_roles(user_id);
		CREATE INDEX idx_role_permissions_role_id ON role_permissions(role_id);

		INSERT INTO roles(name, description) VALUES 
			('admin', 'Administrator with full access'),
			('user', 'Regular user'),
			('moderator', 'Content moderator');

		INSERT INTO permissions(name, description) VALUES 
			('articles.create', 'Create articles'),
			('articles.read', 'Read articles'),
			('articles.update', 'Update articles'),
			('articles.delete', 'Delete articles'),
			('users.read', 'Read user information'),
			('users.manage', 'Manage users');

		INSERT INTO role_permissions(role_id, permission_id) 
			SELECT r.id, p.id FROM roles r, permissions p WHERE r.name = 'admin';

		INSERT INTO role_permissions(role_id, permission_id) 
			SELECT r.id, p.id FROM roles r, permissions p WHERE r.name = 'user' AND p.name LIKE 'articles.%';
	`,
	Down: `
		DROP TABLE IF EXISTS role_permissions;
		DROP TABLE IF EXISTS user_roles;
		DROP TABLE IF EXISTS permissions;
		DROP TABLE IF EXISTS roles;
		DROP TABLE IF EXISTS article;
		DROP TABLE IF EXISTS "user";
	`,
}
