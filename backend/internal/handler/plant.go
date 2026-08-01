package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"succucare/internal/middleware"
	"succucare/internal/model"
	"succucare/pkg/response"
)

func (h *Handler) CreatePlant(c *gin.Context) {
	var p model.Plant
	if err := c.ShouldBindJSON(&p); err != nil {
		response.BindError(c, err)
		return
	}
	if err := h.svc.CreatePlant(middleware.UserID(c), &p); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "创建成功", p)
}

func (h *Handler) ListPlants(c *gin.Context) {
	status := c.Query("status")
	list, err := h.svc.ListPlants(middleware.UserID(c), status)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", list)
}

func (h *Handler) GetPlant(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	plant, err := h.svc.GetPlant(id, middleware.UserID(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", plant)
}

func (h *Handler) UpdatePlant(c *gin.Context) {
	var p model.Plant
	if err := c.ShouldBindJSON(&p); err != nil {
		response.BindError(c, err)
		return
	}
	p.ID, _ = strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.UpdatePlant(middleware.UserID(c), &p); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "更新成功", nil)
}

func (h *Handler) DeletePlant(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.DeletePlant(id, middleware.UserID(c)); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "删除成功", nil)
}
