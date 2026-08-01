package upload

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

func SaveFile(c *gin.Context, field, uploadPath string) (string, error) {
	file, err := c.FormFile(field)
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(uploadPath, 0755); err != nil {
		return "", err
	}

	ext := filepath.Ext(file.Filename)
	if ext == "" {
		ext = ".jpg"
	}
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	dest := filepath.Join(uploadPath, filename)

	if err := c.SaveUploadedFile(file, dest); err != nil {
		return "", err
	}
	return "/uploads/" + filename, nil
}

func SaveReader(r io.Reader, uploadPath, ext string) (string, error) {
	if err := os.MkdirAll(uploadPath, 0755); err != nil {
		return "", err
	}
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	dest := filepath.Join(uploadPath, filename)
	f, err := os.Create(dest)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(f, r); err != nil {
		return "", err
	}
	return "/uploads/" + filename, nil
}
