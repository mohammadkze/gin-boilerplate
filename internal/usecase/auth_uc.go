package usecase

import (
	"github.com/mohammadkze/gin-boilerplate/internal/domain"
)

type authUC struct {
	authRepo domain.AuthRepository
}

func NewAuthUseCase(ar domain.AuthRepository) *authUC {
	return &authUC{authRepo: ar}
}

func (uc *authUC) Refresh(refreshToken string) (*domain.TokenPair, error) {
	ad := &domain.AccessDetails{
		RefreshUUID: refreshToken,
	}

	userID, err := uc.authRepo.FetchAuth(ad)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}

	_ = uc.authRepo.DeleteRefreshToken(refreshToken)

	newTokenDetails, err := uc.authRepo.CreateToken(userID)
	if err != nil {
		return nil, domain.ErrInternal
	}

	err = uc.authRepo.CreateAuth(userID, newTokenDetails)
	if err != nil {
		return nil, domain.ErrInternal
	}

	return &domain.TokenPair{
		AccessToken:  newTokenDetails.AccessUUID,
		RefreshToken: newTokenDetails.RefreshUUID,
	}, nil
}
