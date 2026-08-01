package repository

import (
	"succucare/internal/model"
)

func (r *Repositories) GetUserByOpenID(openid string) (*model.User, error) {
	var u model.User
	err := r.DB.Get(&u, "SELECT * FROM users WHERE openid = ? LIMIT 1", openid)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repositories) CreateUser(u *model.User) (int64, error) {
	res, err := r.DB.NamedExec(
		`INSERT INTO users (openid, unionid, nickname, avatar)
		VALUES (:openid, :unionid, :nickname, :avatar)`, u)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repositories) UpdateUser(u *model.User) error {
	_, err := r.DB.NamedExec(
		`UPDATE users SET nickname=:nickname, avatar=:avatar, updated_at=NOW() WHERE id=:id`, u)
	return err
}

func (r *Repositories) GetUserByID(id int64) (*model.User, error) {
	var u model.User
	err := r.DB.Get(&u, "SELECT * FROM users WHERE id = ? LIMIT 1", id)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
