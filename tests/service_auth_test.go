package tests

import (
	"context"
	"errors"
	"testing"

	"github.com/atozpw/go-billing-mobile-api/internal/service"
	"github.com/atozpw/go-billing-mobile-api/models"
	"golang.org/x/crypto/bcrypt"
)

type fakeUserStore struct {
	user             models.User
	verifyCodeResult bool
	updatedDeviceID  string
	updatedPassword  string
}

func (f *fakeUserStore) FindByID(_ context.Context, _ string) (models.User, error) {
	return f.user, nil
}

func (f *fakeUserStore) VerifyDeviceCode(_ context.Context, _, _ string) (bool, error) {
	return f.verifyCodeResult, nil
}

func (f *fakeUserStore) UpdateDeviceID(_ context.Context, _, deviceID string) error {
	f.updatedDeviceID = deviceID
	return nil
}

func (f *fakeUserStore) UpdatePassword(_ context.Context, _, hashedPassword string) error {
	f.updatedPassword = hashedPassword
	return nil
}

func TestAuthServiceLogin(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash error: %v", err)
	}

	t.Run("success", func(t *testing.T) {
		store := &fakeUserStore{
			user: models.User{
				KarId:    "kasir01",
				KarNama:  "Siti",
				KarPass:  string(hash),
				KpKet:    "Cabang A",
				DeviceId: "dev-1",
			},
		}
		svc := service.NewAuthService(store, "jwt-secret")

		res, err := svc.Login(context.Background(), service.LoginInput{
			Username: "kasir01",
			Password: "secret123",
			DeviceID: "dev-1",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.ID != "kasir01" || res.Token == "" {
			t.Fatalf("unexpected login result: %+v", res)
		}
	})

	t.Run("unregistered device generates verification code", func(t *testing.T) {
		store := &fakeUserStore{
			user: models.User{
				KarId:    "kasir01",
				KarNama:  "Siti",
				KarPass:  string(hash),
				KpKet:    "Cabang A",
				DeviceId: "old-device",
			},
		}
		svc := service.NewAuthService(store, "jwt-secret")

		res, err := svc.Login(context.Background(), service.LoginInput{
			Username: "kasir01",
			Password: "secret123",
			DeviceID: "new-device",
		})
		if !errors.Is(err, service.ErrDeviceUnregistered) {
			t.Fatalf("expected ErrDeviceUnregistered, got %v", err)
		}
		if len(store.updatedDeviceID) != 6 {
			t.Fatalf("expected 6-digit verification code saved, got %q", store.updatedDeviceID)
		}
		if res.Token == "" {
			t.Fatalf("expected token to be returned even when device is unregistered")
		}
	})

	t.Run("wrong password", func(t *testing.T) {
		store := &fakeUserStore{
			user: models.User{KarId: "kasir01", KarPass: string(hash)},
		}
		svc := service.NewAuthService(store, "jwt-secret")

		_, err := svc.Login(context.Background(), service.LoginInput{
			Username: "kasir01",
			Password: "wrong",
			DeviceID: "dev-1",
		})
		if !errors.Is(err, service.ErrInvalidPassword) {
			t.Fatalf("expected ErrInvalidPassword, got %v", err)
		}
	})
}

func TestAuthServiceChangePassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("oldpass"), bcrypt.MinCost)
	user := models.User{KarId: "kasir01", KarNama: "Siti", KarPass: string(hash), KpKet: "Cabang A"}

	store := &fakeUserStore{}
	svc := service.NewAuthService(store, "jwt-secret")

	if _, err := svc.ChangePassword(context.Background(), user, service.ChangePasswordInput{
		CurrentPassword:      "oldpass",
		NewPassword:          "newpass",
		ConfirmationPassword: "different",
	}); !errors.Is(err, service.ErrPasswordMismatch) {
		t.Fatalf("expected ErrPasswordMismatch, got %v", err)
	}

	profile, err := svc.ChangePassword(context.Background(), user, service.ChangePasswordInput{
		CurrentPassword:      "oldpass",
		NewPassword:          "newpass",
		ConfirmationPassword: "newpass",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if profile.ID != "kasir01" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(store.updatedPassword), []byte("newpass")); err != nil {
		t.Fatalf("saved hash does not match new password: %v", err)
	}
}
