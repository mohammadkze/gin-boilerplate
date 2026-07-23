package domain

type Role struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Permission struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UserRole struct {
	UserID int64 `json:"user_id"`
	RoleID int64 `json:"role_id"`
}

type RolePermission struct {
	RoleID       int64 `json:"role_id"`
	PermissionID int64 `json:"permission_id"`
}

type RoleRepository interface {
	FindByName(name string) (*Role, error)
	FindByID(id int64) (*Role, error)
	Create(role *Role) error
	AssignToUser(userID, roleID int64) error
	RemoveFromUser(userID, roleID int64) error
	GetUserRoles(userID int64) ([]Role, error)
}

type PermissionRepository interface {
	FindByName(name string) (*Permission, error)
	FindByID(id int64) (*Permission, error)
	Create(permission *Permission) error
	AssignToRole(roleID, permissionID int64) error
	RemoveFromRole(roleID, permissionID int64) error
	GetRolePermissions(roleID int64) ([]Permission, error)
}

type RBACService interface {
	HasRole(userID int64, roleName string) (bool, error)
	HasPermission(userID int64, permissionName string) (bool, error)
	AssignRole(userID int64, roleName string) error
	RemoveRole(userID int64, roleName string) error
	GrantPermission(roleID int64, permissionName string) error
	RevokePermission(roleID int64, permissionName string) error
}
