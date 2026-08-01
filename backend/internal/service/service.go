package service

import (
	"fmt"
	"time"

	"succucare/config"
	"succucare/internal/model"
	"succucare/internal/repository"
	"succucare/pkg/wechat"
)

type Service struct {
	Repo   *repository.Repositories
	Config *config.Config
	Wechat *wechat.Client
}

func New(repo *repository.Repositories, cfg *config.Config) *Service {
	return &Service{
		Repo:   repo,
		Config: cfg,
		Wechat: wechat.NewClient(cfg.WechatAppID, cfg.WechatSecret),
	}
}

func (s *Service) GenerateCalendarTasks(plant *model.Plant, species *model.Species) ([]model.CareTask, error) {
	base := time.Now().Truncate(24 * time.Hour)
	var tasks []model.CareTask
	if species == nil {
		// 默认任务
		defaultDays := []struct {
			typ  string
			days int
		}{
			{"water", 14},
			{"fertilize", 60},
			{"repot", 365},
		}
		for _, d := range defaultDays {
			tasks = append(tasks, model.CareTask{
				UserID:   plant.UserID,
				PlantID:  plant.ID,
				Type:     d.typ,
				PlanTime: base.AddDate(0, 0, d.days),
				Status:   "pending",
			})
		}
		return tasks, nil
	}

	if plant.LastWatered != nil {
		tasks = append(tasks, model.CareTask{
			UserID:   plant.UserID,
			PlantID:  plant.ID,
			Type:     "water",
			PlanTime: plant.LastWatered.AddDate(0, 0, species.WaterDays),
			Status:   "pending",
		})
	} else {
		tasks = append(tasks, model.CareTask{
			UserID:   plant.UserID,
			PlantID:  plant.ID,
			Type:     "water",
			PlanTime: base.AddDate(0, 0, species.WaterDays),
			Status:   "pending",
		})
	}

	if plant.LastFertilized != nil {
		tasks = append(tasks, model.CareTask{
			UserID:   plant.UserID,
			PlantID:  plant.ID,
			Type:     "fertilize",
			PlanTime: plant.LastFertilized.AddDate(0, 0, species.FertilizeDays),
			Status:   "pending",
		})
	} else {
		tasks = append(tasks, model.CareTask{
			UserID:   plant.UserID,
			PlantID:  plant.ID,
			Type:     "fertilize",
			PlanTime: base.AddDate(0, 0, species.FertilizeDays),
			Status:   "pending",
		})
	}

	tasks = append(tasks, model.CareTask{
		UserID:   plant.UserID,
		PlantID:  plant.ID,
		Type:     "repot",
		PlanTime: base.AddDate(0, 0, species.RepotDays),
		Status:   "pending",
	})

	// 度夏提醒：每年 6 月 1 日
	now := time.Now()
	summer := time.Date(now.Year(), time.June, 1, 0, 0, 0, 0, now.Location())
	if now.After(summer) {
		summer = summer.AddDate(1, 0, 0)
	}
	tasks = append(tasks, model.CareTask{
		UserID:   plant.UserID,
		PlantID:  plant.ID,
		Type:     "summer",
		PlanTime: summer,
		Status:   "pending",
		Note:     species.SummerTip,
	})

	return tasks, nil
}

func (s *Service) SaveCalendarTasks(plant *model.Plant, species *model.Species) error {
	tasks, err := s.GenerateCalendarTasks(plant, species)
	if err != nil {
		return err
	}
	for i := range tasks {
		if _, err := s.Repo.CreateCareTask(&tasks[i]); err != nil {
			return fmt.Errorf("create care task failed: %w", err)
		}
	}
	return nil
}
