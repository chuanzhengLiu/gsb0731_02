package repository

import (
	"succucare/internal/model"
	"time"
)

func (r *Repositories) CreateSubscribeMessage(m *model.SubscribeMessage) (int64, error) {
	res, err := r.DB.NamedExec(
		`INSERT INTO subscribe_messages (user_id, plant_id, task_id, template_id, status)
		VALUES (:user_id, :plant_id, :task_id, :template_id, :status)`, m)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repositories) ListPendingSubscribes(before time.Time) ([]model.SubscribeMessage, error) {
	var list []model.SubscribeMessage
	err := r.DB.Select(
		&list,
		"SELECT * FROM subscribe_messages WHERE status='pending' AND created_at <= ?",
		before)
	return list, err
}

func (r *Repositories) MarkSubscribeSent(id int64) error {
	_, err := r.DB.Exec("UPDATE subscribe_messages SET status='sent', sent_at=NOW() WHERE id=?", id)
	return err
}

func (r *Repositories) MarkSubscribeFailed(id int64) error {
	_, err := r.DB.Exec("UPDATE subscribe_messages SET status='failed' WHERE id=?", id)
	return err
}
