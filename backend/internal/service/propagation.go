package service

import (
	"time"

	"succucare/internal/model"
)

func (s *Service) CreatePropagation(userID int64, p *model.Propagation) error {
	p.UserID = userID
	p.Status = defaultStatus(p.Status, "进行中")
	if p.StartedAt.IsZero() {
		p.StartedAt = model.Date{Time: time.Now()}
	}
	id, err := s.Repo.CreatePropagation(p)
	if err != nil {
		return err
	}
	p.ID = id
	return nil
}

func (s *Service) ListPropagations(userID int64) ([]model.Propagation, error) {
	return s.Repo.ListPropagations(userID)
}

func (s *Service) UpdatePropagation(userID int64, p *model.Propagation) error {
	p.UserID = userID
	return s.Repo.UpdatePropagation(p)
}

func (s *Service) DeletePropagation(id, userID int64) error {
	return s.Repo.DeletePropagation(id, userID)
}
