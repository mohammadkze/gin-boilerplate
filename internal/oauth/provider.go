package oauth

import "context"

type UserInfo struct {
	Sub   string
	Email string
	Name  string
}

type Provider interface {
	AuthCodeURL(state string) string
	Exchange(ctx context.Context, code string) (*UserInfo, error)
}
