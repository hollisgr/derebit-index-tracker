package handler

import "github.com/gin-gonic/gin"

type Repository interface{}

type Handler struct {
	repository Repository
}

func New(repo Repository) *Handler {
	return &Handler{
		repository: repo,
	}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {

}
