package service

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"flash-sale-api/app/model"
	"flash-sale-api/app/repository"
	"flash-sale-api/helper"
)

type AuthService struct {
	users repository.UserRepository
	jwt   *helper.JWTManager
}

func NewAuthService(
	users repository.UserRepository,
	jwtManager *helper.JWTManager,
) *AuthService {
	return &AuthService{
		users: users,
		jwt:   jwtManager,
	}
}

// Register godoc
// @Summary      Daftar akun baru
// @Description  Membuat akun user. Role selalu "user". Password minimal 8 karakter dan harus mengandung huruf serta angka.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      model.RegisterRequest  true  "Data pendaftaran"
// @Success      201   {object}  model.WebResponse{data=model.User}
// @Failure      400   {object}  model.APIErrorResponse
// @Failure      409   {object}  model.APIErrorResponse
// @Failure      422   {object}  model.APIErrorResponse
// @Failure      500   {object}  model.APIErrorResponse
// @Failure      503   {object}  model.APIErrorResponse
// @Router       /auth/register [post]
func (s *AuthService) Register(c *fiber.Ctx) error {
	var req model.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)

	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	if msg := checkPasswordStrength(req.Password); msg != "" {
		return helper.Validation(map[string]string{
			"password": msg,
		})
	}

	hashed, err := helper.HashPassword(req.Password)
	if err != nil {
		return helper.Internal(errors.New("gagal memproses password"))
	}

	// Timeout baru dimulai di sini supaya proses hashing password
	// (yang memakai CPU) tidak memakan jatah waktu operasi database.
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	// Default role "user" untuk mencegah mass assignment
	created, err := s.users.Create(ctx, model.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashed,
		Role:     "user",
		IsActive: true,
	})
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDuplicate):
			return helper.Conflict("username atau email sudah dipakai")
		case errors.Is(err, repository.ErrTimeout):
			return helper.ServiceUnavailable("server sedang sibuk, silakan coba lagi")
		default:
			return helper.Internal(err)
		}
	}

	return helper.Created(c, "pendaftaran berhasil", created,
		"/api/v1/users/"+strconv.Itoa(created.ID))
}

// Login godoc
// @Summary      Login
// @Description  Menukar email dan password dengan access token JWT.
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      model.LoginRequest  true  "Kredensial login"
// @Success      200   {object}  model.WebResponse{data=model.TokenResponse}
// @Failure      400   {object}  model.APIErrorResponse
// @Failure      401   {object}  model.APIErrorResponse
// @Failure      403   {object}  model.APIErrorResponse
// @Failure      422   {object}  model.APIErrorResponse
// @Failure      429   {object}  model.APIErrorResponse
// @Failure      500   {object}  model.APIErrorResponse
// @Failure      503   {object}  model.APIErrorResponse
// @Router       /auth/login [post]
func (s *AuthService) Login(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}

	req.Email = strings.TrimSpace(req.Email)

	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	user, err := s.users.FindByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrTimeout) {
			return helper.ServiceUnavailable("server sedang sibuk, silakan coba lagi")
		}
		helper.VerifyDummyPassword(req.Password)
		return helper.Unauthorized("email atau password salah")
	}

	if !helper.VerifyPassword(user.Password, req.Password) {
		return helper.Unauthorized("email atau password salah")
	}

	if !user.IsActive {
		return helper.Forbidden("akun dinonaktifkan")
	}

	accessToken, err := s.jwt.GenerateAccess(user)
	if err != nil {
		return helper.Internal(err)
	}

	resp := model.TokenResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(s.jwt.AccessTTL().Seconds()),
	}

	return helper.Success(c, fiber.StatusOK, "login berhasil", resp)
}

// Me godoc
// @Summary      Profil user yang sedang login
// @Description  Mengambil data user berdasarkan token JWT.
// @Tags         Auth
// @Produce      json
// @Success      200  {object}  model.WebResponse{data=model.User}
// @Failure      401  {object}  model.APIErrorResponse
// @Failure      500  {object}  model.APIErrorResponse
// @Failure      503  {object}  model.APIErrorResponse
// @Security     BearerAuth
// @Router       /auth/me [get]
func (s *AuthService) Me(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	authUser, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("belum terautentikasi")
	}

	user, err := s.users.FindByID(ctx, authUser.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrTimeout) {
			return helper.ServiceUnavailable("server sedang sibuk, silakan coba lagi")
		}
		return helper.Unauthorized("user tidak ditemukan")
	}

	return helper.Success(c, fiber.StatusOK, "profil berhasil diambil", user)
}
