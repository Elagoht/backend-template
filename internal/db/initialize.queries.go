package db

const (
	// USERS
	QueryCreateTableUsersTable = `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(255) NOT NULL,
		avatar VARCHAR(100),
		passphrase_hash VARCHAR(255),
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE,
		last_login TIMESTAMP WITH TIME ZONE,
		deleted_at TIMESTAMP WITH TIME ZONE,
		role_id INTEGER NOT NULL,
		FOREIGN KEY (role_id) REFERENCES roles(id)
		ON DELETE RESTRICT
	);
	CREATE UNIQUE INDEX IF NOT EXISTS unique_active_email
	ON users(email)
	WHERE deleted_at IS NULL;`
	// ROLE BASED ACCESS CONTROL
	QueryCreateTableRoles = `
	CREATE TABLE IF NOT EXISTS roles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name VARCHAR(50) NOT NULL UNIQUE
	);`
	QueryCreateTablePermission = `
	CREATE TABLE IF NOT EXISTS permissions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name VARCHAR(50) NOT NULL UNIQUE
	);`
	QueryCreateTableRolePermissions = `
	CREATE TABLE IF NOT EXISTS role_permissions (
		role_id INTEGER NOT NULL,
		permission_id INTEGER NOT NULL,
		PRIMARY KEY (role_id, permission_id),
		FOREIGN KEY (role_id) REFERENCES roles(id),
		FOREIGN KEY (permission_id) REFERENCES permissions(id)
	);`
)

var InitializeQueries = []string{
	QueryCreateTableUsersTable,
	QueryCreateTableRoles,
	QueryCreateTablePermission,
	QueryCreateTableRolePermissions,
}
