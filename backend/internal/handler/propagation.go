package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"succucare/internal/middleware"
	"succucare/internal/model"
	"succucare/pkg/response"
)

func (h *Handler) CreatePropagation(c *gin.Context) {
	var p model.Propagation
	if err := c.ShouldBindJSON(&p); err != nil {
		response.BindError(c, err)
		return
	}
	if err := h.svc.CreatePropagation(middleware.UserID(c), &p); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "创建成功", p)
}

func (h *Handler) ListPropagations(c *gin.Context) {
	list, err := h.svc.ListPropagations(middleware.UserID(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", list)
}

func (h *Handler) UpdatePropagation(c *gin.Context) {
	var p model.Propagation
	if err := c.ShouldBindJSON(&p); err != nil {
		response.BindError(c, err)
		return
	}
	p.ID, _ = strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.UpdatePropagation(middleware.UserID(c), &p); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "更新成功", nil)
}

func (h *Handler) DeletePropagation(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.DeletePropagation(id, middleware.UserID(c)); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "删除成功", nil)
}
