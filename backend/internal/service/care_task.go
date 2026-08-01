package service

import (
	"time"

	"succucare/internal/model"
)

func (s *Service) ListCareTasks(userID int64, status, taskType string, start, end time.Time) ([]model.CareTask, error) {
	return s.Repo.ListCareTasks(userID, status, taskType, start, end)
}

func (s *Service) GetCalendar(userID int64, year, month int) (map[string][]model.CareTask, error) {
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	end := start.AddDate(0, 1, 0).Add(-time.Second)
	tasks, err := s.Repo.ListCareTasks(userID, "", "", start, end)
	if err != nil {
		return nil, err
	}
	result := make(map[string][]model.CareTask)
	for _, t := range tasks {
		key := t.PlanTime.Format("2006-01-02")
		result[key] = append(result[key], t)
	}
	return result, nil
}

func (s *Service) DeleteCareTask(userID, taskID int64) error {
	return s.Repo.DeleteCareTask(taskID, userID)
}
