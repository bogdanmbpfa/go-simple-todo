package todo

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Handler serves todo routes on a Gin router.
type Handler struct {
	store *Store
}

// Register mounts create, list, update, and delete on the given router.
func Register(r gin.IRouter, store *Store) {
	h := &Handler{store: store}
	r.POST("/todos", h.Create)
	r.GET("/todos", h.List)
	r.PUT("/todos/:id", h.Update)
	r.DELETE("/todos/:id", h.Delete)
}

func (h *Handler) Create(c *gin.Context) {
	req, ok := bindWrite(c)
	if !ok {
		return
	}
	item := h.store.Create(req.Title, req.Description, req.Completed)
	c.JSON(http.StatusCreated, item)
}

func (h *Handler) List(c *gin.Context) {
	c.JSON(http.StatusOK, h.store.List())
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	req, ok := bindWrite(c)
	if !ok {
		return
	}
	item, err := h.store.Update(id, req.Title, req.Description, req.Completed)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	err := h.store.Delete(id)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "todo not found"})
		return
	}
	c.Status(http.StatusNoContent)
}

func bindWrite(c *gin.Context) (WriteRequest, bool) {
	var req WriteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON"})
		return WriteRequest{}, false
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	if req.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title is required"})
		return WriteRequest{}, false
	}
	return req, true
}

func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return 0, false
	}
	return id, true
}
