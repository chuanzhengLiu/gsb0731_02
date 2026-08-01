package handler

import (
	"github.com/gin-gonic/gin"
	"succucare/pkg/response"
)

func (h *Handler) ListDiagnosisRules(c *gin.Context) {
	list, err := h.svc.ListDiagnosisRules()
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", list)
}

func (h *Handler) Diagnose(c *gin.Context) {
	var req struct {
		Symptom  string   `json:"symptom"`
		Symptoms []string `json:"symptoms"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BindError(c, err)
		return
	}
	var list interface{}
	var err error
	if len(req.Symptoms) > 0 {
		list, err = h.svc.DiagnoseByKeywords(req.Symptoms)
	} else {
		list, err = h.svc.Diagnose(req.Symptom)
	}
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", list)
}
