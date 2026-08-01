package handler

import (
	"net/http"
	"testing"
)

func TestLogin_DevMode(t *testing.T) {
	resetDB(t)

	rec := do(t, http.MethodPost, "/api/v1/auth/login", map[string]interface{}{
		"code":     "devtools-code",
		"nickname": "多肉玩家",
		"avatar":   "https://x/a.png",
	}, "")

	var out struct {
		Token string `json:"token"`
		User  struct {
			ID       int64  `json:"id"`
			Nickname string `json:"nickname"`
		} `json:"user"`
	}
	mustOK(t, rec, &out)
	if out.Token == "" {
		t.Fatal("expected non-empty token")
	}
	if out.User.ID == 0 || out.User.Nickname != "多肉玩家" {
		t.Fatalf("unexpected user: %+v", out.User)
	}

	// 再次登录应复用同一 dev 账号，不重复建号
	rec2 := do(t, http.MethodPost, "/api/v1/auth/login", map[string]interface{}{"code": "again"}, "")
	var out2 struct {
		User struct {
			ID int64 `json:"id"`
		} `json:"user"`
	}
	mustOK(t, rec2, &out2)
	if out2.User.ID != out.User.ID {
		t.Fatalf("expected same dev user id, got %d vs %d", out2.User.ID, out.User.ID)
	}
}

func TestLogin_MissingCode(t *testing.T) {
	resetDB(t)
	rec := do(t, http.MethodPost, "/api/v1/auth/login", map[string]interface{}{"nickname": "x"}, "")
	r := decode(t, rec)
	if r.Code == 0 {
		t.Fatalf("expected bind error for missing code, got code 0")
	}
}

func TestMe_RequiresAuth(t *testing.T) {
	resetDB(t)
	rec := do(t, http.MethodGet, "/api/v1/user/me", nil, "")
	r := decode(t, rec)
	if r.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 code, got %d (%s)", r.Code, r.Message)
	}
}

func TestMe_InvalidToken(t *testing.T) {
	resetDB(t)
	rec := do(t, http.MethodGet, "/api/v1/user/me", nil, "not-a-jwt")
	r := decode(t, rec)
	if r.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for bad token, got %d", r.Code)
	}
}

func TestMe_OK(t *testing.T) {
	resetDB(t)
	token, id := authUser(t, "小明")
	rec := do(t, http.MethodGet, "/api/v1/user/me", nil, token)
	var u struct {
		ID       int64  `json:"id"`
		Nickname string `json:"nickname"`
	}
	mustOK(t, rec, &u)
	if u.ID != id || u.Nickname != "小明" {
		t.Fatalf("unexpected me: %+v", u)
	}
}

func TestUpdateProfile(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "旧名")
	rec := do(t, http.MethodPut, "/api/v1/user/profile", map[string]interface{}{
		"nickname": "新名", "avatar": "https://x/new.png",
	}, token)
	mustOK(t, rec, nil)

	// 验证已更新
	rec2 := do(t, http.MethodGet, "/api/v1/user/me", nil, token)
	var u struct {
		Nickname string `json:"nickname"`
		Avatar   string `json:"avatar"`
	}
	mustOK(t, rec2, &u)
	if u.Nickname != "新名" || u.Avatar != "https://x/new.png" {
		t.Fatalf("profile not updated: %+v", u)
	}
}
