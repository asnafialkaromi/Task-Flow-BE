package auth

import "github.com/gin-gonic/gin"

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service}
}

func (h *Handler) Register(c *gin.Context) {
	var req struct {
		Email    string
		Password string
	}
	c.ShouldBindJSON(&req)

	h.service.Register(req.Email, req.Password)
	c.JSON(201, gin.H{"message": "registered"})
}

func (h *Handler) Login(c *gin.Context) {
	var req struct {
		Email    string
		Password string
	}
	c.ShouldBindJSON(&req)

	token, _ := h.service.Login(req.Email, req.Password)
	c.JSON(200, gin.H{"token": token})
}
