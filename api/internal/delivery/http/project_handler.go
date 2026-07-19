package http

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Farrosy/portfolio-platform/api/internal/domain"
	"github.com/Farrosy/portfolio-platform/api/internal/dto"
	"github.com/Farrosy/portfolio-platform/api/internal/usecase"
	"github.com/Farrosy/portfolio-platform/api/pkg/response"
)

type ProjectHandler struct {
	usecase *usecase.ProjectUsecase
}

func NewProjectHandler(usecase *usecase.ProjectUsecase) *ProjectHandler {
	return &ProjectHandler{usecase: usecase}
}

// Create godoc
// @Summary Create a new project
// @Tags Projects
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateProjectRequest true "Project data"
// @Success 201 {object} dto.SuccessResponseProject
// @Failure 400 {object} dto.ErrorResponseValidation
// @Failure 401 {object} dto.ErrorResponseUnauthorized
// @Router /admin/projects [post]
func (h *ProjectHandler) Create(c *gin.Context) {
	var req dto.CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.usecase.Create(req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "gagal membuat project")
		return
	}

	response.Success(c, http.StatusCreated, "project berhasil dibuat", result)
}

// GetAll godoc
// @Summary Get all projects
// @Tags Projects
// @Produce json
// @Success 200 {object} dto.SuccessResponseProjects
// @Router /public/projects [get]
func (h *ProjectHandler) GetAll(c *gin.Context) {
	result, err := h.usecase.GetAll()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "gagal mengambil data project")
		return
	}

	response.Success(c, http.StatusOK, "berhasil mengambil data project", result)
}

// GetByID godoc
// @Summary Get project by ID
// @Tags Projects
// @Produce json
// @Param id path int true "Project ID"
// @Success 200 {object} dto.SuccessResponseProject
// @Failure 404 {object} dto.ErrorResponseNotFound
// @Router /public/projects/{id} [get]
func (h *ProjectHandler) GetByID(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "id tidak valid")
		return
	}

	result, err := h.usecase.GetByID(id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "project tidak ditemukan")
			return
		}
		response.Error(c, http.StatusInternalServerError, "gagal mengambil data project")
		return
	}

	response.Success(c, http.StatusOK, "berhasil mengambil data project", result)
}

// Update godoc
// @Summary Update an existing project
// @Tags Projects
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "Project ID"
// @Param request body dto.UpdateProjectRequest true "Updated project data"
// @Success 200 {object} dto.SuccessResponseProject
// @Failure 400 {object} dto.ErrorResponseValidation
// @Failure 401 {object} dto.ErrorResponseUnauthorized
// @Failure 404 {object} dto.ErrorResponseNotFound
// @Router /admin/projects/{id} [put]
func (h *ProjectHandler) Update(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "id tidak valid")
		return
	}

	var req dto.UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	result, err := h.usecase.Update(id, req)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "project tidak ditemukan")
			return
		}
		response.Error(c, http.StatusInternalServerError, "gagal update project")
		return
	}

	response.Success(c, http.StatusOK, "project berhasil diupdate", result)
}

// Delete godoc
// @Summary Delete a project
// @Tags Projects
// @Security BearerAuth
// @Produce json
// @Param id path int true "Project ID"
// @Success 200 {object} dto.SuccessResponseProject
// @Failure 401 {object} dto.ErrorResponseUnauthorized
// @Failure 404 {object} dto.ErrorResponseNotFound
// @Router /admin/projects/{id} [delete]
func (h *ProjectHandler) Delete(c *gin.Context) {
	id, err := parseIDParam(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "id tidak valid")
		return
	}

	if err := h.usecase.Delete(id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			response.Error(c, http.StatusNotFound, "project tidak ditemukan")
			return
		}
		response.Error(c, http.StatusInternalServerError, "gagal hapus project")
		return
	}

	response.Success(c, http.StatusOK, "project berhasil dihapus", nil)
}

func parseIDParam(c *gin.Context) (uint, error) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
