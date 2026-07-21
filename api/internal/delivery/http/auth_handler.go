package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Farrosy/portfolio-platform/api/internal/dto"
	"github.com/Farrosy/portfolio-platform/api/internal/usecase"
	"github.com/Farrosy/portfolio-platform/api/pkg/response"
)

type AuthHandler struct {
	usecase *usecase.AuthUsecase
}

func NewAuthHandler(usecase *usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{usecase: usecase}
}

// Login godoc
// @Summary Admin login
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login credentials"
// @Success 200 {object} dto.SuccessResponseLogin
// @Failure 401 {object} dto.ErrorResponseUnauthorized
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.usecase.Login(req)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "email atau password salah")
		return
	}

	response.Success(c, http.StatusOK, "login berhasil", result)
}
