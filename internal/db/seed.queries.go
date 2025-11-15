package db

const (
	SeedRolesSQL = `
	INSERT INTO roles (name)
  VALUES
    ('Admin')
	ON CONFLICT(name) DO NOTHING;
`
	SeedPermissionsSQL = `
	INSERT INTO permissions (name)
  VALUES
    ('user:list'),
    ('user:view'),
    ('user:register'),
    ('user:update'),
    ('user:delete')
	ON CONFLICT(name)
  DO NOTHING;`
	InsertPermissionToRoleSQL = `
  INSERT INTO role_permissions (role_id, permission_id)
  VALUES (?, ?)
  ON CONFLICT(role_id, permission_id)
  DO NOTHING;`
	GetPermissionsSQL = `
  SELECT id, name
  FROM permissions;`
	GetRolesSQL = `
  SELECT id, name
  FROM roles;`
	// Default Admin user seed
	DefaultAdminName       = "Admin"
	DefaultAdminEmail      = "root@admin.dev"
	DefaultAdminPassphrase = "admin123"
	InsertUserSQL          = `
	INSERT INTO users (name, email, passphrase_hash, role_id)
	VALUES (?, ?, ?, ?)
	ON CONFLICT DO NOTHING;`
)

var (
	RolePermissionsMatrix = map[string][]string{
		"Admin": {
			"user:list", "user:view", "user:register", "user:update", "user:delete",
		},
	}
	SeedQueries = []string{
		SeedRolesSQL,
		SeedPermissionsSQL,
	}
)
