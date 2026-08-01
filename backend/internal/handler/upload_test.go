package handler

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// uploadImage 构造 multipart/form-data 请求上传一张图片。
func uploadImage(t *testing.T, token, filename string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := fw.Write(content); err != nil {
		t.Fatalf("write file: %v", err)
	}
	w.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/upload/image", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	testEngine.ServeHTTP(rec, req)
	return rec
}

func TestUploadImage(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")

	rec := uploadImage(t, token, "succulent.jpg", []byte("\xff\xd8\xff\xe0fake-jpeg-bytes"))
	r := mustOK(t, rec, nil)

	var data struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(r.Data, &data); err != nil {
		t.Fatalf("decode url: %v", err)
	}
	if !strings.HasPrefix(data.URL, "/uploads/") {
		t.Fatalf("unexpected url: %q", data.URL)
	}
	// 文件应落到临时上传目录，扩展名保留
	name := strings.TrimPrefix(data.URL, "/uploads/")
	if filepath.Ext(name) != ".jpg" {
		t.Fatalf("expected .jpg ext, got %q", name)
	}
	if _, err := os.Stat(filepath.Join(testUpload, name)); err != nil {
		t.Fatalf("uploaded file not found on disk: %v", err)
	}
}

func TestUploadImage_RequiresAuth(t *testing.T) {
	resetDB(t)
	rec := uploadImage(t, "", "x.jpg", []byte("data"))
	if decode(t, rec).Code != http.StatusUnauthorized {
		t.Fatal("expected 401")
	}
}
