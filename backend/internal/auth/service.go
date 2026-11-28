package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const sessionDuration = 30 * 24 * time.Hour

var dummyPasswordHash, _ = bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)

type Service struct {
	repository       Repository
	now              func() time.Time
	passwordHashCost int
}

func NewService(repository Repository) *Service {
	return &Service{
		repository:       repository,
		now:              time.Now,
		passwordHashCost: bcrypt.DefaultCost,
	}
}

func (service *Service) SignUp(ctx context.Context, input SignUpInput) (Session, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Email = normalizeEmail(input.Email)

	err := validateSignUp(input)
	if err != nil {
		return Session{}, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), service.passwordHashCost)
	if err != nil {
		return Session{}, err
	}

	newUser := User{
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: string(passwordHash),
		CreatedAt:    service.now(),
	}
	user, err := service.repository.CreateUser(ctx, newUser)
	if err != nil {
		return Session{}, err
	}

	return service.startSession(ctx, user)
}

func (service *Service) SignIn(ctx context.Context, input SignInInput) (Session, error) {
	email := normalizeEmail(input.Email)

	user, err := service.repository.FindUserByEmail(ctx, email)
	if errors.Is(err, errNotFound) {
		bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(input.Password))
		return Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password))
	if err != nil {
		return Session{}, ErrInvalidCredentials
	}

	return service.startSession(ctx, user)
}

func (service *Service) SignOut(ctx context.Context, token string) error {
	return service.repository.DeleteSession(ctx, hashToken(token))
}

func (service *Service) Authenticate(ctx context.Context, token string) (User, error) {
	if token == "" {
		return User{}, ErrUnauthenticated
	}

	user, err := service.repository.FindUserBySession(ctx, hashToken(token), service.now())
	if errors.Is(err, errNotFound) {
		return User{}, ErrUnauthenticated
	}
	if err != nil {
		return User{}, err
	}
	return user, nil
}

func (service *Service) startSession(ctx context.Context, user User) (Session, error) {
	token := rand.Text()
	expiresAt := service.now().Add(sessionDuration)

	err := service.repository.CreateSession(ctx, hashToken(token), user.ID, expiresAt)
	if err != nil {
		return Session{}, err
	}
	return Session{User: user, Token: token}, nil
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
