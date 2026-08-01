package service

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"succucare/internal/model"
	"succucare/pkg/wechat"
)

func (s *Service) LoginByCode(code string, userInfo model.User) (string, *model.User, error) {
	var session *wechat.Code2SessionResp
	if s.Config.DevLogin {
		// 开发模式：跳过微信 jscode2session，登录到固定测试账号，便于本地/DevTools 联调。
		// 生产环境请将 dev_login 关闭并配置真实 wechat_appid / wechat_secret。
		session = &wechat.Code2SessionResp{OpenID: "dev-openid"}
	} else {
		s2, err := s.Wechat.Code2Session(code)
		if err != nil {
			return "", nil, err
		}
		session = s2
	}

	u, err := s.Repo.GetUserByOpenID(session.OpenID)
	if errors.Is(err, sql.ErrNoRows) {
		// 用户不存在，创建新用户
		u = &model.User{
			OpenID:   session.OpenID,
			UnionID:  session.UnionID,
			Nickname: userInfo.Nickname,
			Avatar:   userInfo.Avatar,
		}
		id, err := s.Repo.CreateUser(u)
		if err != nil {
			return "", nil, fmt.Errorf("create user failed: %w", err)
		}
		u.ID = id
	} else if err != nil {
		// 数据库查询失败等异常，直接返回错误
		return "", nil, fmt.Errorf("query user failed: %w", err)
	} else {
		if userInfo.Nickname != "" {
			u.Nickname = userInfo.Nickname
		}
		if userInfo.Avatar != "" {
			u.Avatar = userInfo.Avatar
		}
		_ = s.Repo.UpdateUser(u)
	}

	token, err := s.GenerateToken(u.ID)
	if err != nil {
		return "", nil, err
	}
	return token, u, nil
}

func (s *Service) GenerateToken(userID int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(30 * 24 * time.Hour).Unix(),
	})
	return token.SignedString([]byte(s.Config.JWTSecret))
}

func (s *Service) GetUser(id int64) (*model.User, error) {
	return s.Repo.GetUserByID(id)
}
