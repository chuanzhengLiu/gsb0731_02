package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"succucare/internal/middleware"
	"succucare/internal/model"
	"succucare/pkg/response"
)

func (h *Handler) ListPublicPosts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	userID := middleware.UserID(c)
	list, err := h.svc.ListPublicPosts(userID, page, size)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", list)
}

func (h *Handler) GetPost(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	post, err := h.svc.GetPost(id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", post)
}

func (h *Handler) CreatePost(c *gin.Context) {
	var p model.Post
	if err := c.ShouldBindJSON(&p); err != nil {
		response.BindError(c, err)
		return
	}
	id, err := h.svc.CreatePost(middleware.UserID(c), &p)
	if err != nil {
		response.Error(c, err)
		return
	}
	p.ID = id
	response.OK(c, "发布成功", p)
}

func (h *Handler) DeletePost(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.DeletePost(id, middleware.UserID(c)); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "删除成功", nil)
}

func (h *Handler) ToggleLike(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	liked, err := h.svc.ToggleLike(middleware.UserID(c), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", gin.H{"liked": liked})
}

func (h *Handler) ListComments(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	list, err := h.svc.ListComments(id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", list)
}

func (h *Handler) CreateComment(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var cm model.Comment
	if err := c.ShouldBindJSON(&cm); err != nil {
		response.BindError(c, err)
		return
	}
	cm.PostID = id
	if err := h.svc.CreateComment(middleware.UserID(c), &cm); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "评论成功", cm)
}
