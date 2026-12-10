package handler

import (
	"errors"
	"net/http"

	"github.com/atozpw/go-billing-mobile-api/internal/response"
	"github.com/atozpw/go-billing-mobile-api/internal/service"
	"github.com/atozpw/go-billing-mobile-api/middlewares"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type loginRequest struct {
	Username string
	Password string
	DeviceId string
}

type registerDeviceRequest struct {
	DeviceId         string
	VerificationCode string
}

type registerDeviceResponse struct {
	DeviceId string `json:"deviceId"`
}

type changePasswordRequest struct {
	CurrentPassword      string
	NewPassword          string
	ConfirmationPassword string
}

func (h *AuthHandler) Login(c *gin.Context) {
	var body loginRequest
	if err := c.ShouldBind(&body); err != nil {
		response.BadRequest(c, "Gagal memuat Request Body")
		return
	}

	if body.Username == "" {
		response.BadRequest(c, "Username harus diisi")
		return
	}
	if body.Password == "" {
		response.BadRequest(c, "Password harus diisi")
		return
	}
	if body.DeviceId == "" {
		response.BadRequest(c, "Device ID harus diisi")
		return
	}

	result, err := h.authService.Login(c.Request.Context(), service.LoginInput{
		Username: body.Username,
		Password: body.Password,
		DeviceID: body.DeviceId,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUserNotFound):
			response.BadRequest(c, "Username tidak terdaftar")
		case errors.Is(err, service.ErrInvalidPassword):
			response.BadRequest(c, "Password salah")
		case errors.Is(err, service.ErrDeviceUnregistered):
			response.ErrorWithData(c, http.StatusUnauthorized, "Device tidak terdaftar", result)
		default:
			response.InternalError(c, "Terjadi kesalahan saat memproses login")
		}
		return
	}

	response.OK(c, "Login sukses", result)
}

func (h *AuthHandler) Register(c *gin.Context) {
	var body registerDeviceRequest
	if err := c.ShouldBind(&body); err != nil {
		response.BadRequest(c, "Gagal memuat Request Body")
		return
	}
	if body.DeviceId == "" {
		response.BadRequest(c, "Device ID harus diisi")
		return
	}
	if body.VerificationCode == "" {
		response.BadRequest(c, "Kode Verifikasi harus diisi")
		return
	}

	err := h.authService.RegisterDevice(c.Request.Context(), middlewares.CurrentUserID(c), service.RegisterDeviceInput{
		DeviceID:         body.DeviceId,
		VerificationCode: body.VerificationCode,
	})
	if err != nil {
		if errors.Is(err, service.ErrInvalidVerificationCode) {
			response.BadRequest(c, "Kode Verifikasi salah")
			return
		}
		response.InternalError(c, "Terjadi kesalahan saat memperbaharui Device ID")
		return
	}

	response.OK(c, "Perangkat berhasil diregistrasi", registerDeviceResponse{
		DeviceId: body.DeviceId,
	})
}

func (h *AuthHandler) Profile(c *gin.Context) {
	user, ok := middlewares.CurrentUser(c)
	if !ok {
		response.NotFound(c, "Pengguna tidak ditemukan")
		return
	}

	response.OK(c, "Data Pengguna", service.UserProfile{
		ID:    user.KarId,
		Name:  user.KarNama,
		Kopel: user.KpKet,
	})
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	user, ok := middlewares.CurrentUser(c)
	if !ok {
		response.NotFound(c, "Pengguna tidak ditemukan")
		return
	}

	var body changePasswordRequest
	if err := c.ShouldBind(&body); err != nil {
		response.BadRequest(c, "Gagal memuat Request Body")
		return
	}
	if body.CurrentPassword == "" {
		response.BadRequest(c, "Password saat ini harus diisi")
		return
	}
	if body.NewPassword == "" {
		response.BadRequest(c, "Password baru harus diisi")
		return
	}
	if body.ConfirmationPassword == "" {
		response.BadRequest(c, "Konfirmasi Password baru harus diisi")
		return
	}

	profile, err := h.authService.ChangePassword(c.Request.Context(), user, service.ChangePasswordInput{
		CurrentPassword:      body.CurrentPassword,
		NewPassword:          body.NewPassword,
		ConfirmationPassword: body.ConfirmationPassword,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrCurrentPasswordWrong):
			response.BadRequest(c, "Password saat ini salah")
		case errors.Is(err, service.ErrPasswordMismatch):
			response.BadRequest(c, "Konfirmasi Password tidak sesuai")
		default:
			response.InternalError(c, "Terjadi kesalahan saat memperbaharui Password")
		}
		return
	}

	response.OK(c, "Kata sandi berhasil diganti", profile)
}
