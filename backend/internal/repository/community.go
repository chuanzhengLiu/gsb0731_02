package repository

import (
	"succucare/internal/model"
)

func (r *Repositories) CreatePost(p *model.Post) (int64, error) {
	res, err := r.DB.NamedExec(
		`INSERT INTO posts (user_id, plant_id, content, images, is_public)
		VALUES (:user_id, :plant_id, :content, :images, :is_public)`, p)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repositories) ListPublicPosts(userID int64, limit, offset int) ([]model.Post, error) {
	var list []model.Post
	err := r.DB.Select(
		&list,
		`SELECT p.*, u.nickname, u.avatar,
			EXISTS(SELECT 1 FROM likes l WHERE l.post_id=p.id AND l.user_id=?) AS liked
		FROM posts p
		JOIN users u ON p.user_id=u.id
		WHERE p.is_public=TRUE
		ORDER BY p.created_at DESC
		LIMIT ? OFFSET ?`, userID, limit, offset)
	return list, err
}

func (r *Repositories) GetPost(id int64) (*model.Post, error) {
	var p model.Post
	err := r.DB.Get(&p,
		`SELECT p.*, u.nickname, u.avatar
		FROM posts p
		JOIN users u ON p.user_id=u.id
		WHERE p.id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repositories) DeletePost(id, userID int64) error {
	_, err := r.DB.Exec("DELETE FROM posts WHERE id = ? AND user_id = ?", id, userID)
	return err
}

func (r *Repositories) IncrementCommentCount(postID int64) error {
	_, err := r.DB.Exec("UPDATE posts SET comment_count = comment_count + 1 WHERE id = ?", postID)
	return err
}

func (r *Repositories) IncrementLikeCount(postID int64) error {
	_, err := r.DB.Exec("UPDATE posts SET like_count = like_count + 1 WHERE id = ?", postID)
	return err
}

func (r *Repositories) DecrementLikeCount(postID int64) error {
	_, err := r.DB.Exec("UPDATE posts SET like_count = GREATEST(like_count - 1, 0) WHERE id = ?", postID)
	return err
}

func (r *Repositories) CreateComment(c *model.Comment) (int64, error) {
	res, err := r.DB.NamedExec(
		`INSERT INTO comments (post_id, user_id, parent_id, content)
		VALUES (:post_id, :user_id, :parent_id, :content)`, c)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repositories) ListComments(postID int64) ([]model.Comment, error) {
	var list []model.Comment
	err := r.DB.Select(
		&list,
		`SELECT c.*, u.nickname, u.avatar
		FROM comments c
		JOIN users u ON c.user_id=u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at`, postID)
	return list, err
}

func (r *Repositories) GetLike(postID, userID int64) (*model.Like, error) {
	var l model.Like
	err := r.DB.Get(&l, "SELECT * FROM likes WHERE post_id = ? AND user_id = ?", postID, userID)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *Repositories) CreateLike(postID, userID int64) error {
	_, err := r.DB.Exec("INSERT INTO likes (post_id, user_id) VALUES (?, ?)", postID, userID)
	return err
}

func (r *Repositories) DeleteLike(postID, userID int64) error {
	_, err := r.DB.Exec("DELETE FROM likes WHERE post_id = ? AND user_id = ?", postID, userID)
	return err
}
