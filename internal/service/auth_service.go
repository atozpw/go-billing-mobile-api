package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/atozpw/go-billing-mobile-api/helpers"
	"github.com/atozpw/go-billing-mobile-api/models"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound            = errors.New("username tidak terdaftar")
	ErrInvalidPassword         = errors.New("password salah")
	ErrDeviceUnregistered      = errors.New("device tidak terdaftar")
	ErrInvalidVerificationCode = errors.New("kode verifikasi salah")
	ErrCurrentPasswordWrong    = errors.New("password saat ini salah")
	ErrPasswordMismatch        = errors.New("konfirmasi password tidak sesuai")
)

type UserStore interface {
	FindByID(ctx context.Context, karID string) (models.User, error)
	VerifyDeviceCode(ctx context.Context, karID, code string) (bool, error)
	UpdateDeviceID(ctx context.Context, karID, deviceID string) error
	UpdatePassword(ctx context.Context, karID, hashedPassword string) error
}

type LoginInput struct {
	Username string
	Password string
	DeviceID string
}

type LoginResult struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Kopel string `json:"kopel"`
	Token string `json:"token"`
}

type RegisterDeviceInput struct {
	DeviceID         string
	VerificationCode string
}

type ChangePasswordInput struct {
	CurrentPassword      string
	NewPassword          string
	ConfirmationPassword string
}

type UserProfile struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Kopel string `json:"kopel"`
}

type AuthService struct {
	users      UserStore
	secretKey  string
	now        func() time.Time
	randomCode func(int) string
}

func NewAuthService(users UserStore, secretKey string) *AuthService {
	return &AuthService{
		users:      users,
		secretKey:  secretKey,
		now:        time.Now,
		randomCode: helpers.RandomCode,
	}
}

func (s *AuthService) Login(ctx context.Context, input LoginInput) (LoginResult, error) {
	user, err := s.users.FindByID(ctx, input.Username)
	if err != nil {
		return LoginResult{}, fmt.Errorf("find user: %w", err)
	}
	if user.KarId == "" {
		return LoginResult{}, ErrUserNotFound
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.KarPass), []byte(input.Password)); err != nil {
		return LoginResult{}, ErrInvalidPassword
	}

	now := s.now()
	duration := time.Duration(24 - now.Hour())
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.KarId,
		"exp": now.Add(time.Hour * duration).Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.secretKey))
	if err != nil {
		return LoginResult{}, fmt.Errorf("sign token: %w", err)
	}

	result := LoginResult{
		ID:    user.KarId,
		Name:  user.KarNama,
		Kopel: user.KpKet,
		Token: tokenString,
	}

	if user.DeviceId != input.DeviceID {
		code := s.randomCode(6)
		if err := s.users.UpdateDeviceID(ctx, input.Username, code); err != nil {
			return LoginResult{}, fmt.Errorf("store verification code: %w", err)
		}
		return result, ErrDeviceUnregistered
	}

	return result, nil
}

func (s *AuthService) RegisterDevice(ctx context.Context, karID string, input RegisterDeviceInput) error {
	valid, err := s.users.VerifyDeviceCode(ctx, karID, input.VerificationCode)
	if err != nil {
		return fmt.Errorf("verify device code: %w", err)
	}
	if !valid {
		return ErrInvalidVerificationCode
	}

	if err := s.users.UpdateDeviceID(ctx, karID, input.DeviceID); err != nil {
		return fmt.Errorf("update device id: %w", err)
	}
	return nil
}

func (s *AuthService) ChangePassword(ctx context.Context, user models.User, input ChangePasswordInput) (UserProfile, error) {
	if err := bcrypt.CompareHashAndPassword([]byte(user.KarPass), []byte(input.CurrentPassword)); err != nil {
		return UserProfile{}, ErrCurrentPasswordWrong
	}

	if input.ConfirmationPassword != input.NewPassword {
		return UserProfile{}, ErrPasswordMismatch
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return UserProfile{}, fmt.Errorf("hash password: %w", err)
	}

	if err := s.users.UpdatePassword(ctx, user.KarId, string(hash)); err != nil {
		return UserProfile{}, fmt.Errorf("update password: %w", err)
	}

	return UserProfile{
		ID:    user.KarId,
		Name:  user.KarNama,
		Kopel: user.KpKet,
	}, nil
}
