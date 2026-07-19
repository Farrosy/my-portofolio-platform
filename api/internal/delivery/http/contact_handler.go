package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Farrosy/portfolio-platform/api/internal/dto"
	apiqueue "github.com/Farrosy/portfolio-platform/api/internal/queue"
	"github.com/Farrosy/portfolio-platform/api/pkg/response"
	sharedqueue "github.com/Farrosy/portfolio-platform/shared/queue"
)

type ContactHandler struct {
	publisher *apiqueue.RedisPublisher
}

func NewContactHandler(publisher *apiqueue.RedisPublisher) *ContactHandler {
	return &ContactHandler{publisher: publisher}
}

func (h *ContactHandler) SubmitContact(c *gin.Context) {
	var req dto.ContactRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	msg := sharedqueue.ContactMessage{
		Name:      req.Name,
		Email:     req.Email,
		Message:   req.Message,
		CreatedAt: time.Now(),
	}

	if err := h.publisher.PublishContactMessage(c.Request.Context(), msg); err != nil {
		response.Error(c, http.StatusInternalServerError, "gagal mengirim pesan, coba lagi nanti")
		return
	}

	response.Success(c, http.StatusOK, "pesan berhasil dikirim", nil)
}
