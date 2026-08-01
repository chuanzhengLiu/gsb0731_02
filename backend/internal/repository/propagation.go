package repository

import (
	"succucare/internal/model"
)

func (r *Repositories) CreatePropagation(p *model.Propagation) (int64, error) {
	res, err := r.DB.NamedExec(
		`INSERT INTO propagations (user_id, plant_id, method, species_name, started_at, status, images, note)
		VALUES (:user_id, :plant_id, :method, :species_name, :started_at, :status, :images, :note)`, p)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repositories) ListPropagations(userID int64) ([]model.Propagation, error) {
	var list []model.Propagation
	err := r.DB.Select(&list, "SELECT * FROM propagations WHERE user_id = ? ORDER BY created_at DESC", userID)
	return list, err
}

func (r *Repositories) GetPropagation(id, userID int64) (*model.Propagation, error) {
	var p model.Propagation
	err := r.DB.Get(&p, "SELECT * FROM propagations WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repositories) UpdatePropagation(p *model.Propagation) error {
	_, err := r.DB.NamedExec(
		`UPDATE propagations SET plant_id=:plant_id, method=:method, species_name=:species_name, started_at=:started_at, status=:status, images=:images, note=:note, updated_at=NOW() WHERE id=:id AND user_id=:user_id`, p)
	return err
}

func (r *Repositories) DeletePropagation(id, userID int64) error {
	_, err := r.DB.Exec("DELETE FROM propagations WHERE id = ? AND user_id = ?", id, userID)
	return err
}
