package handler

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"succucare/internal/middleware"
	"succucare/internal/model"
	"succucare/pkg/response"
)

func (h *Handler) CreateGrowthRecord(c *gin.Context) {
	var rec model.GrowthRecord
	if err := c.ShouldBindJSON(&rec); err != nil {
		response.BindError(c, err)
		return
	}
	if err := h.svc.CreateGrowthRecord(middleware.UserID(c), &rec); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "记录成功", rec)
}

func (h *Handler) ListGrowthRecords(c *gin.Context) {
	plantID, _ := strconv.ParseInt(c.Param("plant_id"), 10, 64)
	list, err := h.svc.ListGrowthRecords(plantID, middleware.UserID(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", list)
}

func (h *Handler) DeleteGrowthRecord(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.DeleteGrowthRecord(id, middleware.UserID(c)); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "删除成功", nil)
}

func (h *Handler) CompareRecords(c *gin.Context) {
	plantID, _ := strconv.ParseInt(c.Param("plant_id"), 10, 64)
	start, _ := time.Parse("2006-01-02", c.Query("start"))
	end, _ := time.Parse("2006-01-02", c.Query("end"))
	list, err := h.svc.CompareRecords(plantID, middleware.UserID(c), start, end)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", list)
}
