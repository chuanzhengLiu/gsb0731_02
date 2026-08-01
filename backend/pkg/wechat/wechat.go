package wechat

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type Client struct {
	appID  string
	secret string
}

func NewClient(appID, secret string) *Client {
	return &Client{appID: appID, secret: secret}
}

type Code2SessionResp struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

func (c *Client) Code2Session(code string) (*Code2SessionResp, error) {
	u := url.Values{}
	u.Set("appid", c.appID)
	u.Set("secret", c.secret)
	u.Set("js_code", code)
	u.Set("grant_type", "authorization_code")

	api := "https://api.weixin.qq.com/sns/jscode2session?" + u.Encode()
	resp, err := http.Get(api)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var r Code2SessionResp
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, err
	}
	if r.ErrCode != 0 {
		return nil, fmt.Errorf("wechat err %d: %s", r.ErrCode, r.ErrMsg)
	}
	return &r, nil
}

type AccessTokenResp struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}

func (c *Client) GetAccessToken() (string, error) {
	u := url.Values{}
	u.Set("appid", c.appID)
	u.Set("secret", c.secret)
	u.Set("grant_type", "client_credential")

	api := "https://api.weixin.qq.com/cgi-bin/token?" + u.Encode()
	resp, err := http.Get(api)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var r AccessTokenResp
	if err := json.Unmarshal(body, &r); err != nil {
		return "", err
	}
	if r.ErrCode != 0 {
		return "", fmt.Errorf("wechat err %d: %s", r.ErrCode, r.ErrMsg)
	}
	return r.AccessToken, nil
}
