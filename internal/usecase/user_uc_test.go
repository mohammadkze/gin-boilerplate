package usecase

import (
	"testing"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/mohammadkze/gin-boilerplate/internal/mocks"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func TestUserUseCase_Register(t *testing.T) {
	userRepo := mocks.NewMockUserRepo()
	authRepo := mocks.NewMockAuthRepo()
	uc := NewUserUseCase(userRepo, authRepo, nil)

	t.Run("successful registration", func(t *testing.T) {
		user, err := uc.Register("Test User", "test@example.com", "password123")
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.Equal(t, "Test User", user.Name)
		assert.Equal(t, "test@example.com", user.Email)
	})

	t.Run("duplicate email", func(t *testing.T) {
		_, err := uc.Register("Test User 2", "test@example.com", "password123")
		assert.Error(t, err)
		assert.Equal(t, domain.ErrConflict, err)
	})
}

func TestUserUseCase_Login(t *testing.T) {
	userRepo := mocks.NewMockUserRepo()
	authRepo := mocks.NewMockAuthRepo()
	uc := NewUserUseCase(userRepo, authRepo, nil)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	user := &domain.User{
		Email:    "test@example.com",
		Password: string(hashedPassword),
		Name:     "Test User",
	}
	userRepo.Users[1] = user

	t.Run("successful login", func(t *testing.T) {
		user, token, err := uc.Login("test@example.com", "password123")
		assert.NoError(t, err)
		assert.NotNil(t, user)
		assert.NotNil(t, token)
	})

	t.Run("invalid email", func(t *testing.T) {
		user, token, err := uc.Login("wrong@example.com", "password123")
		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Nil(t, token)
	})

	t.Run("invalid password", func(t *testing.T) {
		user, token, err := uc.Login("test@example.com", "wrongpassword")
		assert.Error(t, err)
		assert.Nil(t, user)
		assert.Nil(t, token)
	})
}
