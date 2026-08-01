package service

import "succucare/internal/model"

func (s *Service) ListSpecies(search, family string, page, size int) ([]model.Species, error) {
	if size <= 0 {
		size = 20
	}
	offset := (page - 1) * size
	if offset < 0 {
		offset = 0
	}
	return s.Repo.ListSpecies(search, family, size, offset)
}

func (s *Service) GetSpecies(id int64) (*model.Species, error) {
	return s.Repo.GetSpecies(id)
}

func (s *Service) CreateCustomSpecies(userID int64, sp *model.Species) (int64, error) {
	sp.UserID = &userID
	sp.IsCustom = true
	return s.Repo.CreateSpecies(sp)
}
