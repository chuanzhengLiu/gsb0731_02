package handler

import (
	"github.com/gin-gonic/gin"
	"succucare/config"
	"succucare/internal/middleware"
	"succucare/internal/service"
	"succucare/pkg/response"
)

type Handler struct {
	svc *service.Service
	cfg *config.Config
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc, cfg: svc.Config}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")

	api.POST("/auth/login", h.Login)
	api.GET("/species", h.ListSpecies)
	api.GET("/species/:id", h.GetSpecies)
	api.GET("/diagnosis/rules", h.ListDiagnosisRules)
	api.POST("/diagnosis", h.Diagnose)
	api.GET("/posts", h.ListPublicPosts)
	api.GET("/posts/:id", h.GetPost)
	api.GET("/posts/:id/comments", h.ListComments)

	auth := api.Group("", middleware.Auth(h.cfg))
	{
		auth.GET("/user/me", h.Me)
		auth.PUT("/user/profile", h.UpdateProfile)
		auth.POST("/upload/image", h.UploadImage)

		auth.POST("/plants", h.CreatePlant)
		auth.GET("/plants", h.ListPlants)
		auth.GET("/plants/:id", h.GetPlant)
		auth.PUT("/plants/:id", h.UpdatePlant)
		auth.DELETE("/plants/:id", h.DeletePlant)

		auth.POST("/species/custom", h.CreateCustomSpecies)

		auth.GET("/care-tasks", h.ListCareTasks)
		auth.GET("/care-tasks/calendar", h.GetCalendar)
		auth.POST("/care-tasks/:id/complete", h.CompleteCareTask)
		auth.DELETE("/care-tasks/:id", h.DeleteCareTask)

		auth.POST("/growth-records", h.CreateGrowthRecord)
		auth.GET("/growth-records/plant/:plant_id", h.ListGrowthRecords)
		auth.DELETE("/growth-records/:id", h.DeleteGrowthRecord)
		auth.GET("/growth-records/plant/:plant_id/compare", h.CompareRecords)

		auth.POST("/propagations", h.CreatePropagation)
		auth.GET("/propagations", h.ListPropagations)
		auth.PUT("/propagations/:id", h.UpdatePropagation)
		auth.DELETE("/propagations/:id", h.DeletePropagation)

		auth.POST("/posts", h.CreatePost)
		auth.DELETE("/posts/:id", h.DeletePost)
		auth.POST("/posts/:id/like", h.ToggleLike)
		auth.POST("/posts/:id/comments", h.CreateComment)
	}

	r.NoRoute(func(c *gin.Context) {
		response.Fail(c, 404, "接口不存在")
	})
}
