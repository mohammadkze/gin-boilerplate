package domain

import "time"

type User struct {
	ID        int64      `json:"id" db:"id"`
	Email     string     `json:"email" db:"email"`
	Password  string     `json:"-" db:"password"`
	Name      string     `json:"name" db:"name"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	CreatedBy int64      `json:"created_by" db:"created_by"`
	UpdatedBy int64      `json:"updated_by" db:"updated_by"`
}

func (u *User) SoftDelete() {
	now := time.Now()
	u.DeletedAt = &now
}

func (u *User) IsDeleted() bool {
	return u.DeletedAt != nil
}

type UserRepository interface {
	FindByEmail(email string) (*User, error)
	FindByID(id int64) (*User, error)
	Create(user *User) error
	Update(user *User) error
	SoftDelete(id int64) error
	EmailExists(email string) (bool, error)
}

type UserUseCase interface {
	Login(email, password string) (*User, *TokenPair, error)
	Register(name, email, password string) (*User, error)
	Logout(userID int64) error
	UpdateProfile(userID int64, name, email string) error
	DeleteAccount(userID int64) error
}
