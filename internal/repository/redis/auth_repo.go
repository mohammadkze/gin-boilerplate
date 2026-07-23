package redis

import (
	"strconv"
	"time"

	"github.com/mohammadkze/gin-boilerplate/internal/domain"
	"github.com/go-redis/redis/v7"
)

type authRepo struct {
	client *redis.Client
}

func NewAuthRepository(client *redis.Client) *authRepo {
	return &authRepo{client: client}
}

func (r *authRepo) CreateAuth(userID int64, ad *domain.AccessDetails) error {
	at := time.Unix(ad.AccessExp, 0)
	rt := time.Unix(ad.RefreshExp, 0)
	now := time.Now()

	errAccess := r.client.Set(ad.AccessUUID, strconv.Itoa(int(userID)), at.Sub(now)).Err()
	if errAccess != nil {
		return errAccess
	}

	errRefresh := r.client.Set(ad.RefreshUUID, strconv.Itoa(int(userID)), rt.Sub(now)).Err()
	if errRefresh != nil {
		return errRefresh
	}
	return nil
}

func (r *authRepo) CreateToken(userID int64) (*domain.AccessDetails, error) {
	ad := &domain.AccessDetails{
		AccessExp:  time.Now().Add(time.Minute * 15).Unix(),
		AccessUUID: strconv.FormatInt(time.Now().UnixNano(), 10),
		RefreshExp: time.Now().Add(time.Hour * 24 * 7).Unix(),
		RefreshUUID: strconv.FormatInt(time.Now().UnixNano()+1, 10),
		UserID:     userID,
	}
	return ad, nil
}

func (r *authRepo) FetchAuth(ad *domain.AccessDetails) (int64, error) {
	userid, err := r.client.Get(ad.AccessUUID).Result()
	if err != nil {
		return 0, err
	}
	userID, _ := strconv.ParseInt(userid, 10, 64)
	return userID, nil
}

func (r *authRepo) DeleteAuth(uuid string) (int64, error) {
	deleted, err := r.client.Del(uuid).Result()
	if err != nil {
		return 0, err
	}
	return deleted, nil
}

func (r *authRepo) DeleteRefreshToken(uuid string) error {
	return r.client.Del(uuid).Err()
}
