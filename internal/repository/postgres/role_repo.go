package postgres

import (
	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/jmoiron/sqlx"
)

type roleRepo struct {
	db *sqlx.DB
}

func NewRoleRepository(db *sqlx.DB) *roleRepo {
	return &roleRepo{db: db}
}

func (r *roleRepo) FindByName(name string) (*domain.Role, error) {
	role := &domain.Role{}
	err := r.db.Get(role, "SELECT id, name, description FROM roles WHERE name=$1", name)
	if err != nil {
		return nil, err
	}
	return role, nil
}

func (r *roleRepo) FindByID(id int64) (*domain.Role, error) {
	role := &domain.Role{}
	err := r.db.Get(role, "SELECT id, name, description FROM roles WHERE id=$1", id)
	if err != nil {
		return nil, err
	}
	return role, nil
}

func (r *roleRepo) Create(role *domain.Role) error {
	err := r.db.QueryRow(
		"INSERT INTO roles(name, description) VALUES($1, $2) RETURNING id",
		role.Name, role.Description,
	).Scan(&role.ID)
	return err
}

func (r *roleRepo) AssignToUser(userID, roleID int64) error {
	_, err := r.db.Exec(
		"INSERT INTO user_roles(user_id, role_id) VALUES($1, $2) ON CONFLICT DO NOTHING",
		userID, roleID)
	return err
}

func (r *roleRepo) RemoveFromUser(userID, roleID int64) error {
	_, err := r.db.Exec("DELETE FROM user_roles WHERE user_id=$1 AND role_id=$2", userID, roleID)
	return err
}

func (r *roleRepo) GetUserRoles(userID int64) ([]domain.Role, error) {
	var roles []domain.Role
	err := r.db.Select(&roles,
		`SELECT r.id, r.name, r.description 
		 FROM roles r 
		 INNER JOIN user_roles ur ON r.id = ur.role_id 
		 WHERE ur.user_id=$1`, userID)
	if err != nil {
		return nil, err
	}
	return roles, nil
}
