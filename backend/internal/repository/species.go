package repository

import (
	"succucare/internal/model"
)

func (r *Repositories) ListSpecies(search string, family string, limit, offset int) ([]model.Species, error) {
	q := "SELECT * FROM species WHERE is_custom = FALSE"
	args := []interface{}{}
	if search != "" {
		q += " AND (name LIKE ? OR category LIKE ?)"
		args = append(args, "%"+search+"%", "%"+search+"%")
	}
	if family != "" {
		q += " AND family = ?"
		args = append(args, family)
	}
	q += " ORDER BY id LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	var list []model.Species
	err := r.DB.Select(&list, q, args...)
	return list, err
}

func (r *Repositories) GetSpecies(id int64) (*model.Species, error) {
	var s model.Species
	err := r.DB.Get(&s, "SELECT * FROM species WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repositories) CreateSpecies(s *model.Species) (int64, error) {
	res, err := r.DB.NamedExec(
		`INSERT INTO species (name, category, family, water_days, fertilize_days, repot_days, sunlight, summer_tip, description, image, is_custom, user_id)
		VALUES (:name, :category, :family, :water_days, :fertilize_days, :repot_days, :sunlight, :summer_tip, :description, :image, :is_custom, :user_id)`, s)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}
