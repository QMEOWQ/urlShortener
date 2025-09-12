package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/QMEOWQ/urlShortener/internal/model"
	"github.com/QMEOWQ/urlShortener/internal/repo"
)

type PasswordHasher interface {
	HashPassword(password string) (string, error)
	ComparePassword(hashedPassword, password string) bool
}

type UserCacher interface {
	GetEmailCode(ctx context.Context, email string) (string, error)
	SetEmailCode(ctx context.Context, email, code string) error
}

type EmailSender interface {
	Send(email, emailCode string) error
}

type NumberRandomizer interface {
	Generate() string
}

type JWTer interface {
	Generate(email string, userID int) (string, error)
}

type UserService struct {
	querier          repo.Querier
	passwordHasher   PasswordHasher
	jwter            JWTer
	userCacher       UserCacher
	emailSender      EmailSender
	numberRandomizer NumberRandomizer
}

func NewUserService(db *sql.DB, p PasswordHasher, j JWTer, u UserCacher, e EmailSender, n NumberRandomizer) *UserService {
	return &UserService{
		querier:          repo.New(db),
		passwordHasher:   p,
		jwter:            j,
		userCacher:       u,
		emailSender:      e,
		numberRandomizer: n,
	}
}

func (s *UserService) Login(ctx context.Context, req model.LoginRequest) (*model.LoginResponse, error) {
	user, err := s.querier.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	if !s.passwordHasher.ComparePassword(user.PasswordHash, req.Password) {
		return nil, model.ErrUserNameOrPasswordIncorrect
	}

	accessToken, err := s.jwter.Generate(user.Email, int(user.ID))
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	return &model.LoginResponse{
		AccessToken: accessToken,
		Email:       user.Email,
		UserID:      int(user.ID),
	}, nil
}

func (s *UserService) IsEmailAvailable(ctx context.Context, email string) error {
	isAvailable, err := s.querier.IsEmailAvailable(ctx, email)
	if err != nil {
		return err
	}

	if !isAvailable {
		return model.ErrEmailAlreadyExists
	}

	return nil
}

func (s *UserService) Register(ctx context.Context, req model.RegisterRequest) (*model.LoginResponse, error) {
	// Check if emailcode is correct
	emailCode, err := s.userCacher.GetEmailCode(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to get email code from cache: %w", err)
	}

	if emailCode != req.EmailCode {
		return nil, model.ErrEmailCodeNotEqual
	}

	// hash password
	hash, err := s.passwordHasher.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// insert into db
	row, err := s.querier.CreateUser(ctx, repo.CreateUserParams{
		PasswordHash: hash,
		Email:        req.Email,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// generate access token
	accessToken, err := s.jwter.Generate(req.Email, int(row.ID))
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	return &model.LoginResponse{
		AccessToken: accessToken,
		Email:       req.Email,
		UserID:      int(row.ID),
	}, nil
}

func (s *UserService) SendEmailCode(ctx context.Context, email string) error {
	emailCode := s.numberRandomizer.Generate()

	if err := s.emailSender.Send(email, emailCode); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	if err := s.userCacher.SetEmailCode(ctx, email, emailCode); err != nil {
		return fmt.Errorf("failed to set email code in cache: %w", err)
	}

	return nil
}

func (s *UserService) ResetPassword(ctx context.Context, req model.ForgetPasswordReqeust) (*model.LoginResponse, error) {
	emailCode, err := s.userCacher.GetEmailCode(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if emailCode != req.EmailCode {
		return nil, model.ErrEmailCodeNotEqual
	}

	hash, err := s.passwordHasher.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// update password in db
	user, err := s.querier.UpdatePasswordByEmail(ctx, repo.UpdatePasswordByEmailParams{
		PasswordHash: hash,
		UpdatedAt:    time.Now(),
		Email:        req.Email,
	})
	if err != nil {
		return nil, err
	}

	accessToken, err := s.jwter.Generate(user.Email, int(user.ID))
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		AccessToken: accessToken,
		Email:       user.Email,
		UserID:      int(user.ID),
	}, nil
}
