package domain

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type AccessDetails struct {
	AccessUUID  string
	UserID      int64
	AccessExp   int64
	RefreshUUID string
	RefreshExp  int64
}

type AuthRepository interface {
	CreateToken(userID int64) (*AccessDetails, error)
	CreateAuth(userID int64, ad *AccessDetails) error
	FetchAuth(ad *AccessDetails) (int64, error)
	DeleteAuth(uuid string) (int64, error)
	DeleteRefreshToken(uuid string) error
}

type AuthUseCase interface {
	Refresh(refreshToken string) (*TokenPair, error)
}
