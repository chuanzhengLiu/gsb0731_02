package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"succucare/config"
	"succucare/internal/handler"
	"succucare/internal/repository"
	"succucare/internal/service"
	"succucare/pkg/response"
)

func main() {
	cfg := config.Load()

	db, err := repository.NewDB(cfg.MySQLDSN)
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}
	defer db.Close()

	repo := repository.New(db)
	svc := service.New(repo, cfg)
	h := handler.New(svc)

	r := gin.Default()
	r.Static("/uploads", cfg.UploadPath)
	r.GET("/ping", func(c *gin.Context) {
		response.OK(c, "pong", nil)
	})

	h.RegisterRoutes(r)

	log.Printf("server listening on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
