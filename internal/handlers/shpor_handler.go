package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"probn-api/internal/repository"
)

type ShporHandler struct {
	repo *repository.ShporRepository
}

func NewShporHandler(repo *repository.ShporRepository) *ShporHandler {
	return &ShporHandler{repo: repo}
}

func (h *ShporHandler) GetAll(c *gin.Context) {
	shpors, err := h.repo.GetAll(c.Request.Context())
	if err != nil {
		log.Printf("GetAll shpors error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, shpors)
}
