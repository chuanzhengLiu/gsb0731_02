package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"succucare/internal/model"
	"succucare/internal/middleware"
	"succucare/pkg/response"
)

func (h *Handler) ListSpecies(c *gin.Context) {
	search := c.Query("search")
	family := c.Query("family")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, err := h.svc.ListSpecies(search, family, page, size)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", list)
}

func (h *Handler) GetSpecies(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BindError(c, err)
		return
	}
	sp, err := h.svc.GetSpecies(id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", sp)
}

func (h *Handler) CreateCustomSpecies(c *gin.Context) {
	var sp model.Species
	if err := c.ShouldBindJSON(&sp); err != nil {
		response.BindError(c, err)
		return
	}
	id, err := h.svc.CreateCustomSpecies(middleware.UserID(c), &sp)
	if err != nil {
		response.Error(c, err)
		return
	}
	sp.ID = id
	response.OK(c, "创建成功", sp)
}
