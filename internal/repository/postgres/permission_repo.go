package postgres

import (
	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/jmoiron/sqlx"
)

type permissionRepo struct {
	db *sqlx.DB
}

func NewPermissionRepository(db *sqlx.DB) *permissionRepo {
	return &permissionRepo{db: db}
}

func (r *permissionRepo) FindByName(name string) (*domain.Permission, error) {
	perm := &domain.Permission{}
	err := r.db.Get(perm, "SELECT id, name, description FROM permissions WHERE name=$1", name)
	if err != nil {
		return nil, err
	}
	return perm, nil
}

func (r *permissionRepo) FindByID(id int64) (*domain.Permission, error) {
	perm := &domain.Permission{}
	err := r.db.Get(perm, "SELECT id, name, description FROM permissions WHERE id=$1", id)
	if err != nil {
		return nil, err
	}
	return perm, nil
}

func (r *permissionRepo) Create(permission *domain.Permission) error {
	err := r.db.QueryRow(
		"INSERT INTO permissions(name, description) VALUES($1, $2) RETURNING id",
		permission.Name, permission.Description,
	).Scan(&permission.ID)
	return err
}

func (r *permissionRepo) AssignToRole(roleID, permissionID int64) error {
	_, err := r.db.Exec(
		"INSERT INTO role_permissions(role_id, permission_id) VALUES($1, $2) ON CONFLICT DO NOTHING",
		roleID, permissionID)
	return err
}

func (r *permissionRepo) RemoveFromRole(roleID, permissionID int64) error {
	_, err := r.db.Exec("DELETE FROM role_permissions WHERE role_id=$1 AND permission_id=$2", roleID, permissionID)
	return err
}

func (r *permissionRepo) GetRolePermissions(roleID int64) ([]domain.Permission, error) {
	var perms []domain.Permission
	err := r.db.Select(&perms,
		`SELECT p.id, p.name, p.description 
		 FROM permissions p 
		 INNER JOIN role_permissions rp ON p.id = rp.permission_id 
		 WHERE rp.role_id=$1`, roleID)
	if err != nil {
		return nil, err
	}
	return perms, nil
}
