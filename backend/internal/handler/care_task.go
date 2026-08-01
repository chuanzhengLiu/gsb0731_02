package handler

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"succucare/internal/middleware"
	"succucare/pkg/response"
)

func (h *Handler) ListCareTasks(c *gin.Context) {
	status := c.Query("status")
	typ := c.Query("type")
	start, _ := time.Parse("2006-01-02", c.Query("start"))
	end, _ := time.Parse("2006-01-02", c.Query("end"))
	list, err := h.svc.ListCareTasks(middleware.UserID(c), status, typ, start, end)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", list)
}

func (h *Handler) GetCalendar(c *gin.Context) {
	year, _ := strconv.Atoi(c.DefaultQuery("year", time.Now().Format("2006")))
	month, _ := strconv.Atoi(c.DefaultQuery("month", time.Now().Format("1")))
	cal, err := h.svc.GetCalendar(middleware.UserID(c), year, month)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", cal)
}

func (h *Handler) CompleteCareTask(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Note string `json:"note"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		// note is optional, ignore bind error
		body.Note = ""
	}
	if err := h.svc.CompleteCareTask(middleware.UserID(c), id, body.Note); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "完成养护", nil)
}

func (h *Handler) DeleteCareTask(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.svc.DeleteCareTask(middleware.UserID(c), id); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "删除成功", nil)
}
