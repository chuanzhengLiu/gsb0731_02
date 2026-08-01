package service

import (
	"time"

	"succucare/internal/model"
)

func (s *Service) CreatePlant(userID int64, p *model.Plant) error {
	p.UserID = userID
	p.Status = defaultStatus(p.Status, "healthy")
	if p.AcquiredAt.IsZero() {
		p.AcquiredAt = model.Date{Time: time.Now()}
	}

	id, err := s.Repo.CreatePlant(p)
	if err != nil {
		return err
	}
	p.ID = id

	var species *model.Species
	if p.SpeciesID != nil {
		sp, err := s.Repo.GetSpecies(*p.SpeciesID)
		if err == nil {
			species = sp
			if p.SpeciesName == "" {
				p.SpeciesName = sp.Name
			}
		}
	}

	return s.SaveCalendarTasks(p, species)
}

func (s *Service) UpdatePlant(userID int64, p *model.Plant) error {
	old, err := s.Repo.GetPlant(p.ID, userID)
	if err != nil {
		return err
	}
	p.UserID = userID
	p.SpeciesID = old.SpeciesID
	return s.Repo.UpdatePlant(p)
}

func (s *Service) ListPlants(userID int64, status string) ([]model.Plant, error) {
	return s.Repo.ListPlants(userID, status)
}

func (s *Service) GetPlant(id, userID int64) (*model.Plant, error) {
	return s.Repo.GetPlant(id, userID)
}

func (s *Service) DeletePlant(id, userID int64) error {
	return s.Repo.DeletePlant(id, userID)
}

func (s *Service) CompleteCareTask(userID, taskID int64, note string) error {
	t, err := s.Repo.GetCareTask(taskID, userID)
	if err != nil {
		return err
	}
	now := time.Now()
	switch t.Type {
	case "water":
		_ = s.Repo.UpdateLastWatered(t.PlantID, now)
	case "fertilize":
		_ = s.Repo.UpdateLastFertilized(t.PlantID, now)
	}
	// 生成下一次同类任务
	plant, err := s.Repo.GetPlant(t.PlantID, userID)
	if err == nil && plant.SpeciesID != nil {
		sp, err := s.Repo.GetSpecies(*plant.SpeciesID)
		if err == nil {
			next := t.PlanTime
			switch t.Type {
			case "water":
				next = next.AddDate(0, 0, sp.WaterDays)
			case "fertilize":
				next = next.AddDate(0, 0, sp.FertilizeDays)
			}
			if t.Type == "water" || t.Type == "fertilize" {
				_, _ = s.Repo.CreateCareTask(&model.CareTask{
					UserID:   userID,
					PlantID:  t.PlantID,
					Type:     t.Type,
					PlanTime: next,
					Status:   "pending",
				})
			}
		}
	}
	return s.Repo.CompleteCareTask(taskID, userID, note)
}

func defaultStatus(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
