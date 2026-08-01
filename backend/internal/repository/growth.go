package repository

import (
	"succucare/internal/model"
	"time"
)

func (r *Repositories) CreateGrowthRecord(rec *model.GrowthRecord) (int64, error) {
	res, err := r.DB.NamedExec(
		`INSERT INTO growth_records (user_id, plant_id, record_at, images, height, width, note)
		VALUES (:user_id, :plant_id, :record_at, :images, :height, :width, :note)`, rec)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repositories) ListGrowthRecords(plantID, userID int64) ([]model.GrowthRecord, error) {
	var list []model.GrowthRecord
	err := r.DB.Select(&list,
		"SELECT * FROM growth_records WHERE plant_id = ? AND user_id = ? ORDER BY record_at DESC",
		plantID, userID)
	return list, err
}

func (r *Repositories) GetGrowthRecord(id, userID int64) (*model.GrowthRecord, error) {
	var rec model.GrowthRecord
	err := r.DB.Get(&rec, "SELECT * FROM growth_records WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *Repositories) DeleteGrowthRecord(id, userID int64) error {
	_, err := r.DB.Exec("DELETE FROM growth_records WHERE id = ? AND user_id = ?", id, userID)
	return err
}

func (r *Repositories) GetRecordsByDateRange(plantID, userID int64, start, end time.Time) ([]model.GrowthRecord, error) {
	var list []model.GrowthRecord
	err := r.DB.Select(&list,
		"SELECT * FROM growth_records WHERE plant_id = ? AND user_id = ? AND record_at BETWEEN ? AND ? ORDER BY record_at",
		plantID, userID, start, end)
	return list, err
}
