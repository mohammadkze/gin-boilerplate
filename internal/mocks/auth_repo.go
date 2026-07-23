package mocks

import (
	"github.com/mohammadkze/gin-boilerplate/internal/domain"
)

type MockAuthRepo struct {
	Tokens map[string]int64
	Counter int64
}

func NewMockAuthRepo() *MockAuthRepo {
	return &MockAuthRepo{
		Tokens:  make(map[string]int64),
		Counter: 1,
	}
}

func (m *MockAuthRepo) CreateToken(userID int64) (*domain.AccessDetails, error) {
	ad := &domain.AccessDetails{
		AccessUUID:  "access_" + string(rune(m.Counter)),
		RefreshUUID: "refresh_" + string(rune(m.Counter)),
		UserID:      userID,
		AccessExp:   9999999999,
		RefreshExp:  9999999999,
	}
	m.Counter++
	return ad, nil
}

func (m *MockAuthRepo) CreateAuth(userID int64, ad *domain.AccessDetails) error {
	m.Tokens[ad.AccessUUID] = userID
	m.Tokens[ad.RefreshUUID] = userID
	return nil
}

func (m *MockAuthRepo) FetchAuth(ad *domain.AccessDetails) (int64, error) {
	if userID, ok := m.Tokens[ad.AccessUUID]; ok {
		return userID, nil
	}
	return 0, domain.ErrUnauthorized
}

func (m *MockAuthRepo) DeleteAuth(uuid string) (int64, error) {
	if _, ok := m.Tokens[uuid]; ok {
		delete(m.Tokens, uuid)
		return 1, nil
	}
	return 0, nil
}

func (m *MockAuthRepo) DeleteRefreshToken(uuid string) error {
	delete(m.Tokens, uuid)
	return nil
}
