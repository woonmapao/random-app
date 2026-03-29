package ports

type TokenManager interface {
	IssuePair(userID uint, username string) (accessToken, refreshToken string, err error)
	ParseRefreshToken(refreshToken string) (userID uint, username string, err error)
}
