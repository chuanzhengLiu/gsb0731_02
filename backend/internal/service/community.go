package service

import (
	"fmt"
	"time"

	"succucare/internal/model"
)

func (s *Service) CreatePost(userID int64, p *model.Post) (int64, error) {
	p.UserID = userID
	id, err := s.Repo.CreatePost(p)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Service) ListPublicPosts(userID int64, page, size int) ([]model.Post, error) {
	if size <= 0 {
		size = 10
	}
	offset := (page - 1) * size
	if offset < 0 {
		offset = 0
	}
	return s.Repo.ListPublicPosts(userID, size, offset)
}

func (s *Service) GetPost(id int64) (*model.Post, error) {
	return s.Repo.GetPost(id)
}

func (s *Service) DeletePost(id, userID int64) error {
	return s.Repo.DeletePost(id, userID)
}

func (s *Service) CreateComment(userID int64, c *model.Comment) error {
	c.UserID = userID
	id, err := s.Repo.CreateComment(c)
	if err != nil {
		return err
	}
	c.ID = id
	return s.Repo.IncrementCommentCount(c.PostID)
}

func (s *Service) ListComments(postID int64) ([]model.Comment, error) {
	return s.Repo.ListComments(postID)
}

func (s *Service) ToggleLike(userID, postID int64) (bool, error) {
	_, err := s.Repo.GetLike(postID, userID)
	if err == nil {
		if err := s.Repo.DeleteLike(postID, userID); err != nil {
			return false, err
		}
		return false, s.Repo.DecrementLikeCount(postID)
	}
	if err := s.Repo.CreateLike(postID, userID); err != nil {
		return false, err
	}
	return true, s.Repo.IncrementLikeCount(postID)
}

func (s *Service) SendSubscribeMessage(userID, plantID, taskID int64, templateID string, data map[string]string) error {
	// 实际发送需调用微信小程序订阅消息接口
	// 此处记录消息并返回
	m := &model.SubscribeMessage{
		UserID:     userID,
		PlantID:    plantID,
		TaskID:     taskID,
		TemplateID: templateID,
		Status:     "pending",
	}
	_, err := s.Repo.CreateSubscribeMessage(m)
	if err != nil {
		return fmt.Errorf("save subscribe message failed: %w", err)
	}
	// TODO: 调用 wechat API 发送
	_ = data
	_ = time.Now()
	return nil
}
