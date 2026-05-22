package handler

import (
	"errors"
	"net/http"
	"strconv"

	"radius/internal/service"
	"radius/pkg/response"

	"github.com/gin-gonic/gin"
)

type PostHandler struct {
	posts service.PostService
}

type postRequest struct {
	Title   string `json:"title" binding:"required,max=200"`
	Content string `json:"content" binding:"required"`
}

func NewPostHandler(posts service.PostService) *PostHandler {
	return &PostHandler{posts: posts}
}

func (h *PostHandler) Create(c *gin.Context) {
	var req postRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 40001, err.Error())
		return
	}

	post, err := h.posts.Create(c.GetUint("user_id"), req.Title, req.Content)
	if err != nil {
		response.Error(c, http.StatusBadRequest, 40002, err.Error())
		return
	}
	response.Success(c, post)
}

func (h *PostHandler) List(c *gin.Context) {
	page := parsePositiveInt(c.DefaultQuery("page", "1"), 1)
	pageSize := parsePositiveInt(c.DefaultQuery("page_size", "10"), 10)

	posts, err := h.posts.List(c.GetUint("user_id"), page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, 50001, err.Error())
		return
	}
	response.Success(c, posts)
}

func (h *PostHandler) Get(c *gin.Context) {
	postID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	post, err := h.posts.Get(c.GetUint("user_id"), postID)
	if err != nil {
		h.handlePostError(c, err)
		return
	}
	response.Success(c, post)
}

func (h *PostHandler) Update(c *gin.Context) {
	postID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req postRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, 40001, err.Error())
		return
	}

	post, err := h.posts.Update(c.GetUint("user_id"), postID, req.Title, req.Content)
	if err != nil {
		h.handlePostError(c, err)
		return
	}
	response.Success(c, post)
}

func (h *PostHandler) Delete(c *gin.Context) {
	postID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	if err := h.posts.Delete(c.GetUint("user_id"), postID); err != nil {
		h.handlePostError(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

func (h *PostHandler) handlePostError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrPostNotFound) {
		response.Error(c, http.StatusNotFound, 40401, err.Error())
		return
	}
	response.Error(c, http.StatusBadRequest, 40002, err.Error())
}

func parseIDParam(c *gin.Context, name string) (uint, bool) {
	value, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || value == 0 {
		response.Error(c, http.StatusBadRequest, 40003, "invalid id")
		return 0, false
	}
	return uint(value), true
}

func parsePositiveInt(value string, fallback int) int {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}
