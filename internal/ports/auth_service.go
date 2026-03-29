package ports

import "context"

type AuthService interface {
	Register(ctx context.Context, username, password string) error
	Login(ctx context.Context, username, password string) (accessToken string, newRefresh string, err error)
	Refresh(ctx context.Context, refreshToken string) (accessToken string, newRefresh string, err error)
}
