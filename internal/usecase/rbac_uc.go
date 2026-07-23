package usecase

import (
	"github.com/mohammadkze/gin-boilerplate/internal/domain"
)

type rbacUC struct {
	roleRepo       domain.RoleRepository
	permRepo       domain.PermissionRepository
	userRoleCache  map[int64][]domain.Role
	rolePermCache  map[int64][]domain.Permission
}

func NewRBACUseCase(roleRepo domain.RoleRepository, permRepo domain.PermissionRepository) *rbacUC {
	return &rbacUC{
		roleRepo:      roleRepo,
		permRepo:      permRepo,
		userRoleCache: make(map[int64][]domain.Role),
		rolePermCache: make(map[int64][]domain.Permission),
	}
}

func (uc *rbacUC) HasRole(userID int64, roleName string) (bool, error) {
	roles, err := uc.roleRepo.GetUserRoles(userID)
	if err != nil {
		return false, err
	}

	for _, role := range roles {
		if role.Name == roleName {
			return true, nil
		}
	}
	return false, nil
}

func (uc *rbacUC) HasPermission(userID int64, permissionName string) (bool, error) {
	roles, err := uc.roleRepo.GetUserRoles(userID)
	if err != nil {
		return false, err
	}

	for _, role := range roles {
		perms, err := uc.permRepo.GetRolePermissions(role.ID)
		if err != nil {
			continue
		}

		for _, perm := range perms {
			if perm.Name == permissionName {
				return true, nil
			}
		}
	}
	return false, nil
}

func (uc *rbacUC) AssignRole(userID int64, roleName string) error {
	role, err := uc.roleRepo.FindByName(roleName)
	if err != nil {
		return err
	}
	return uc.roleRepo.AssignToUser(userID, role.ID)
}

func (uc *rbacUC) RemoveRole(userID int64, roleName string) error {
	role, err := uc.roleRepo.FindByName(roleName)
	if err != nil {
		return err
	}
	return uc.roleRepo.RemoveFromUser(userID, role.ID)
}

func (uc *rbacUC) GrantPermission(roleID int64, permissionName string) error {
	perm, err := uc.permRepo.FindByName(permissionName)
	if err != nil {
		return err
	}
	return uc.permRepo.AssignToRole(roleID, perm.ID)
}

func (uc *rbacUC) RevokePermission(roleID int64, permissionName string) error {
	perm, err := uc.permRepo.FindByName(permissionName)
	if err != nil {
		return err
	}
	return uc.permRepo.RemoveFromRole(roleID, perm.ID)
}
