package usecase

import (
	"errors"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type userUC struct {
	userRepo domain.UserRepository
	authRepo domain.AuthRepository
	smsProv  domain.SMSProvider
}

func NewUserUseCase(ur domain.UserRepository, ar domain.AuthRepository, sms domain.SMSProvider) *userUC {
	return &userUC{userRepo: ur, authRepo: ar, smsProv: sms}
}

func (uc *userUC) Login(email, password string) (*domain.User, *domain.TokenPair, error) {
	user, err := uc.userRepo.FindByEmail(email)
	if err != nil {
		return nil, nil, domain.ErrUnauthorized
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, nil, domain.ErrUnauthorized
	}

	tokenDetails, err := uc.authRepo.CreateToken(user.ID)
	if err != nil {
		return nil, nil, domain.ErrInternal
	}

	err = uc.authRepo.CreateAuth(user.ID, tokenDetails)
	if err != nil {
		return nil, nil, domain.ErrInternal
	}

	token := &domain.TokenPair{
		AccessToken:  tokenDetails.AccessUUID,
		RefreshToken: tokenDetails.RefreshUUID,
	}

	return user, token, nil
}

func (uc *userUC) Register(name, email, password string) (*domain.User, error) {
	exists, err := uc.userRepo.EmailExists(email)
	if err != nil {
		return nil, domain.ErrInternal
	}
	if exists {
		return nil, domain.ErrConflict
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, domain.ErrInternal
	}

	user := &domain.User{
		Email:    email,
		Password: string(hashedPassword),
		Name:     name,
	}

	err = uc.userRepo.Create(user)
	if err != nil {
		return nil, domain.ErrInternal
	}

	return user, nil
}

func (uc *userUC) Logout(userID int64) error {
	_, err := uc.authRepo.DeleteAuth("access_" + string(rune(userID)))
	return err
}

func (uc *userUC) UpdateProfile(userID int64, name, email string) error {
	user, err := uc.userRepo.FindByID(userID)
	if err != nil {
		return domain.ErrNotFound
	}

	user.Name = name
	user.Email = email
	return uc.userRepo.Update(user)
}

func (uc *userUC) DeleteAccount(userID int64) error {
	return uc.userRepo.SoftDelete(userID)
}

func (uc *userUC) FindByID(id int64) (*domain.User, error) {
	user, err := uc.userRepo.FindByID(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	return user, nil
}

func (uc *userUC) SendSMS(to, message string) error {
	if uc.smsProv == nil {
		return errors.New("SMS provider not configured")
	}
	return uc.smsProv.Send(to, message)
}
