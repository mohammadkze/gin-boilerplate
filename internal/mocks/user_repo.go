package mocks

import (
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
)

type MockUserRepo struct {
	Users  map[int64]*domain.User
	Emails map[string]bool
	Counter int64
}

func NewMockUserRepo() *MockUserRepo {
	return &MockUserRepo{
		Users:   make(map[int64]*domain.User),
		Emails:  make(map[string]bool),
		Counter: 1,
	}
}

func (m *MockUserRepo) FindByEmail(email string) (*domain.User, error) {
	for _, user := range m.Users {
		if user.Email == email && user.DeletedAt == nil {
			return user, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *MockUserRepo) FindByID(id int64) (*domain.User, error) {
	if user, ok := m.Users[id]; ok && user.DeletedAt == nil {
		return user, nil
	}
	return nil, domain.ErrNotFound
}

func (m *MockUserRepo) Create(user *domain.User) error {
	user.ID = m.Counter
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	m.Counter++
	m.Users[user.ID] = user
	m.Emails[user.Email] = true
	return nil
}

func (m *MockUserRepo) Update(user *domain.User) error {
	if existing, ok := m.Users[user.ID]; ok && existing.DeletedAt == nil {
		existing.Name = user.Name
		existing.Email = user.Email
		existing.UpdatedAt = time.Now()
		return nil
	}
	return domain.ErrNotFound
}

func (m *MockUserRepo) SoftDelete(id int64) error {
	if user, ok := m.Users[id]; ok && user.DeletedAt == nil {
		now := time.Now()
		user.DeletedAt = &now
		return nil
	}
	return domain.ErrNotFound
}

func (m *MockUserRepo) EmailExists(email string) (bool, error) {
	return m.Emails[email], nil
}
