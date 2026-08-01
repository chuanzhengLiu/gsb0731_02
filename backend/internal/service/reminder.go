package service

import (
	"time"

	"succucare/internal/model"
)

// ReminderJob should be run periodically to send pending care reminders.
func (s *Service) ReminderJob() {
	tasks, err := s.Repo.GetPendingTasksBefore(time.Now().Add(24 * time.Hour))
	if err != nil {
		return
	}
	for _, t := range tasks {
		_ = t
		// TODO: collect reminders and send via WeChat subscribe message API
	}
}

func (s *Service) MarkReminderSent(task model.CareTask) error {
	_, err := s.Repo.CreateSubscribeMessage(&model.SubscribeMessage{
		UserID:     task.UserID,
		PlantID:    task.PlantID,
		TaskID:     task.ID,
		TemplateID: s.Config.WechatTemplateID,
		Status:     "pending",
	})
	return err
}
