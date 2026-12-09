package service

//go:generate mockgen -source=user_auth.go -destination=../mocks/service/mock_user_auth.go -package=service

import (
	"context"
	"database/sql"
	"fmt"
	"gophemart/internal/model"
)

// UserAuthService сервис регистрации/авторизации и обработки токенов
type UserAuthService struct {
	repo           UserRepository
	hasher         Hasher
	tokenGenerator TokenGenerator
}

type UserRepository interface {
	FindByID(ctx context.Context, userID uint64) (*model.User, error)
	FindByIDLock(ctx context.Context, tx *sql.Tx, userID uint64) (*model.User, error)
	FindByCredential(ctx context.Context, login, passwordHash string) (*model.User, error)
	CreateNew(ctx context.Context, model *model.User) (*model.User, error)
	WithdrawBalanceTx(ctx context.Context, tx *sql.Tx, userID uint64, amount float64) error
	IncreaseBalanceTx(ctx context.Context, tx *sql.Tx, userID uint64, amount float64) error
}

// Hasher интерфейс хэшера пароля
type Hasher interface {
	Hash(data []byte) (string, error)
}

// TokenGenerator интерфейс генератора токена
type TokenGenerator interface {
	GenerateToken(customData *CustomData) (string, error)
	ParseSignedToken(signedToken string) (*CustomData, error)
}

type userIDContextKey struct{}

var userIDKey = userIDContextKey{}

func NewUserAuthService(repo UserRepository, hasher Hasher, tokenGenerator TokenGenerator) *UserAuthService {
	return &UserAuthService{
		repo:           repo,
		hasher:         hasher,
		tokenGenerator: tokenGenerator,
	}
}

// Register регистрирует нового пользователя по переданным username, password - возвращает авторизационный токен при успехе, либо ошибку
func (s *UserAuthService) Register(ctx context.Context, username, password string) (string, error) {
	passwordHash, err := s.hasher.Hash([]byte(password))
	if err != nil {
		return "", err
	}

	user := model.CreateNewUser(username, passwordHash)

	user, err = s.repo.CreateNew(ctx, user)
	if err != nil {
		return "", err
	}

	signedToken, err := s.tokenGenerator.GenerateToken(&CustomData{
		UserID: *user.ID,
	})

	return signedToken, err
}

// Login авторизует нового пользователя по переданным username, password - возвращает авторизационный токен при успехе, либо ошибку
func (s *UserAuthService) Login(ctx context.Context, username, password string) (string, error) {
	passwordHash, err := s.hasher.Hash([]byte(password))
	if err != nil {
		return "", err
	}

	user, err := s.repo.FindByCredential(ctx, username, passwordHash)
	if err != nil {
		return "", err
	}

	signedToken, err := s.tokenGenerator.GenerateToken(&CustomData{
		UserID: *user.ID,
	})

	return signedToken, err
}

// ParseStoreUserIDCtx парсит переданный signedToken, сохраняет его в контекст и возвращает его
func (s *UserAuthService) ParseStoreUserIDCtx(ctx context.Context, signedToken string) (context.Context, error) {
	tokenData, err := s.tokenGenerator.ParseSignedToken(signedToken)
	if err != nil {
		return ctx, err
	}

	return context.WithValue(ctx, userIDKey, tokenData.UserID), nil
}

// GetUserIDFromContext возвращает имя пользователя из контекста
func (s *UserAuthService) GetUserIDFromContext(ctx context.Context) (uint64, error) {
	userID, ok := ctx.Value(userIDKey).(uint64)
	if !ok {
		return 0, fmt.Errorf("userID not found in context")
	}

	return userID, nil
}
