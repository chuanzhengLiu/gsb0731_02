package handler

import (
	"github.com/gin-gonic/gin"
	"succucare/pkg/response"
	"succucare/pkg/upload"
)

func (h *Handler) UploadImage(c *gin.Context) {
	url, err := upload.SaveFile(c, "file", h.cfg.UploadPath)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "上传成功", gin.H{"url": url})
}
