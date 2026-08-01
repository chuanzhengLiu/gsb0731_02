package handler

import (
	"github.com/gin-gonic/gin"
	"succucare/internal/middleware"
	"succucare/internal/model"
	"succucare/pkg/response"
)

type loginReq struct {
	Code     string `json:"code" binding:"required"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

func (h *Handler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BindError(c, err)
		return
	}
	token, u, err := h.svc.LoginByCode(req.Code, model.User{Nickname: req.Nickname, Avatar: req.Avatar})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "登录成功", gin.H{
		"token": token,
		"user":  u,
	})
}

func (h *Handler) Me(c *gin.Context) {
	u, err := h.svc.GetUser(middleware.UserID(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "ok", u)
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	var u model.User
	if err := c.ShouldBindJSON(&u); err != nil {
		response.BindError(c, err)
		return
	}
	u.ID = middleware.UserID(c)
	if err := h.svc.Repo.UpdateUser(&u); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "更新成功", nil)
}
