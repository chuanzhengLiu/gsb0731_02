package service

import (
	"encoding/json"
	"time"

	"succucare/internal/model"
)

func (s *Service) CreateGrowthRecord(userID int64, rec *model.GrowthRecord) error {
	rec.UserID = userID
	if rec.RecordAt.IsZero() {
		rec.RecordAt = model.Date{Time: time.Now()}
	}
	id, err := s.Repo.CreateGrowthRecord(rec)
	if err != nil {
		return err
	}
	rec.ID = id
	return nil
}

func (s *Service) ListGrowthRecords(plantID, userID int64) ([]model.GrowthRecord, error) {
	return s.Repo.ListGrowthRecords(plantID, userID)
}

func (s *Service) DeleteGrowthRecord(id, userID int64) error {
	return s.Repo.DeleteGrowthRecord(id, userID)
}

func (s *Service) CompareRecords(plantID, userID int64, start, end time.Time) ([]model.GrowthRecord, error) {
	return s.Repo.GetRecordsByDateRange(plantID, userID, start, end)
}

func ImagesToJSON(images []string) string {
	if len(images) == 0 {
		return ""
	}
	b, _ := json.Marshal(images)
	return string(b)
}
