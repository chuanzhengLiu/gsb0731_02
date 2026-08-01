package repository

import (
	"succucare/internal/model"
	"time"
)

func (r *Repositories) CreateCareTask(t *model.CareTask) (int64, error) {
	res, err := r.DB.NamedExec(
		"INSERT INTO care_tasks (user_id, plant_id, `type`, plan_time, status, note) "+
			"VALUES (:user_id, :plant_id, :type, :plan_time, :status, :note)", t)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repositories) GetCareTask(id, userID int64) (*model.CareTask, error) {
	var t model.CareTask
	err := r.DB.Get(&t, "SELECT * FROM care_tasks WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repositories) ListCareTasks(userID int64, status, taskType string, start, end time.Time) ([]model.CareTask, error) {
	q := "SELECT * FROM care_tasks WHERE user_id = ?"
	args := []interface{}{userID}
	if status != "" {
		q += " AND status = ?"
		args = append(args, status)
	}
	if taskType != "" {
		q += " AND `type` = ?"
		args = append(args, taskType)
	}
	if !start.IsZero() {
		q += " AND plan_time >= ?"
		args = append(args, start)
	}
	if !end.IsZero() {
		q += " AND plan_time <= ?"
		args = append(args, end)
	}
	q += " ORDER BY plan_time"
	var list []model.CareTask
	err := r.DB.Select(&list, q, args...)
	return list, err
}

func (r *Repositories) CompleteCareTask(id, userID int64, note string) error {
	_, err := r.DB.Exec(
		"UPDATE care_tasks SET status='done', done_time=NOW(), note=? WHERE id=? AND user_id=?",
		note, id, userID)
	return err
}

func (r *Repositories) DeleteCareTask(id, userID int64) error {
	_, err := r.DB.Exec("DELETE FROM care_tasks WHERE id = ? AND user_id = ?", id, userID)
	return err
}

func (r *Repositories) GetPendingTasksBefore(before time.Time) ([]model.CareTask, error) {
	var list []model.CareTask
	err := r.DB.Select(&list, "SELECT * FROM care_tasks WHERE status='pending' AND plan_time <= ? ORDER BY plan_time", before)
	return list, err
}
