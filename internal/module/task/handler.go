package task

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service}
}

func (h *Handler) GetTasks(c *gin.Context) {
	userID := c.GetUint("user_id")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	var completed *bool
	if v := c.Query("completed"); v != "" {
		val := v == "true"
		completed = &val
	}

	tasks, total, _ := h.service.GetTasks(userID, page, limit, completed)

	c.JSON(200, gin.H{
		"data":  tasks,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *Handler) CreateTask(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req struct {
		Title string `json:"title"`
	}
	c.ShouldBindJSON(&req)

	h.service.CreateTask(userID, req.Title)
	c.JSON(201, gin.H{"message": "task created"})
}

func (h *Handler) UpdateTask(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))

	var req struct {
		Title     string `json:"title"`
		Completed bool   `json:"completed"`
	}
	c.ShouldBindJSON(&req)

	h.service.UpdateTask(userID, uint(id), req.Title, req.Completed)
	c.JSON(200, gin.H{"message": "task updated"})
}

func (h *Handler) DeleteTask(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))

	h.service.DeleteTask(userID, uint(id))
	c.JSON(200, gin.H{"message": "task deleted"})
}
