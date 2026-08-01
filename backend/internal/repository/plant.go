package repository

import (
	"succucare/internal/model"
	"time"
)

func (r *Repositories) CreatePlant(p *model.Plant) (int64, error) {
	res, err := r.DB.NamedExec(
		`INSERT INTO plants (user_id, species_id, name, species_name, pot_size, acquired_at, status, location, note, avatar)
		VALUES (:user_id, :species_id, :name, :species_name, :pot_size, :acquired_at, :status, :location, :note, :avatar)`, p)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repositories) UpdatePlant(p *model.Plant) error {
	_, err := r.DB.NamedExec(
		`UPDATE plants SET name=:name, pot_size=:pot_size, acquired_at=:acquired_at, status=:status, location=:location, note=:note, avatar=:avatar, updated_at=NOW() WHERE id=:id AND user_id=:user_id`, p)
	return err
}

func (r *Repositories) GetPlant(id, userID int64) (*model.Plant, error) {
	var p model.Plant
	err := r.DB.Get(&p, "SELECT * FROM plants WHERE id = ? AND user_id = ?", id, userID)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repositories) ListPlants(userID int64, status string) ([]model.Plant, error) {
	q := "SELECT * FROM plants WHERE user_id = ?"
	args := []interface{}{userID}
	if status != "" {
		q += " AND status = ?"
		args = append(args, status)
	}
	q += " ORDER BY created_at DESC"
	var list []model.Plant
	err := r.DB.Select(&list, q, args...)
	return list, err
}

func (r *Repositories) DeletePlant(id, userID int64) error {
	_, err := r.DB.Exec("DELETE FROM plants WHERE id = ? AND user_id = ?", id, userID)
	return err
}

func (r *Repositories) UpdateLastWatered(plantID int64, t time.Time) error {
	_, err := r.DB.Exec("UPDATE plants SET last_watered = ? WHERE id = ?", t, plantID)
	return err
}

func (r *Repositories) UpdateLastFertilized(plantID int64, t time.Time) error {
	_, err := r.DB.Exec("UPDATE plants SET last_fertilized = ? WHERE id = ?", t, plantID)
	return err
}
