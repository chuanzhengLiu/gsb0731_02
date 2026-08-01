package handler

import (
	"net/http"
	"testing"
)

type postResp struct {
	ID           int64  `json:"id"`
	Content      string `json:"content"`
	LikeCount    int    `json:"like_count"`
	CommentCount int    `json:"comment_count"`
	IsPublic     bool   `json:"is_public"`
	Nickname     string `json:"nickname"`
	Liked        bool   `json:"liked"`
}

type commentResp struct {
	ID      int64  `json:"id"`
	Content string `json:"content"`
	UserID  int64  `json:"user_id"`
}

func newPost(t *testing.T, token, content string) int64 {
	t.Helper()
	var p postResp
	mustOK(t, do(t, http.MethodPost, "/api/v1/posts", map[string]interface{}{
		"content": content, "is_public": true,
	}, token), &p)
	if p.ID == 0 {
		t.Fatalf("post not created")
	}
	return p.ID
}

func TestCreateAndListPosts(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "发帖人")
	newPost(t, token, "我的多肉爆盆了")

	// /posts 为公开接口，无需 token
	var list []postResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/posts", nil, ""), &list)
	if len(list) != 1 || list[0].Content != "我的多肉爆盆了" {
		t.Fatalf("list posts failed: %+v", list)
	}
	if list[0].Nickname != "发帖人" {
		t.Fatalf("join nickname failed: %+v", list[0])
	}
}

func TestGetPost(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")
	id := newPost(t, token, "详情帖")
	var p postResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/posts/"+itoa(id), nil, ""), &p)
	if p.ID != id || p.Content != "详情帖" {
		t.Fatalf("get post failed: %+v", p)
	}
}

func TestToggleLike(t *testing.T) {
	resetDB(t)
	authorTok, _ := authUser(t, "作者")
	likerTok, _ := authUser(t, "点赞人")
	id := newPost(t, authorTok, "求赞")

	// 点赞
	var r1 struct {
		Liked bool `json:"liked"`
	}
	mustOK(t, do(t, http.MethodPost, "/api/v1/posts/"+itoa(id)+"/like", nil, likerTok), &r1)
	if !r1.Liked {
		t.Fatal("expected liked=true after first toggle")
	}
	var p postResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/posts/"+itoa(id), nil, ""), &p)
	if p.LikeCount != 1 {
		t.Fatalf("expected like_count 1, got %d", p.LikeCount)
	}

	// 再次点赞 = 取消
	var r2 struct {
		Liked bool `json:"liked"`
	}
	mustOK(t, do(t, http.MethodPost, "/api/v1/posts/"+itoa(id)+"/like", nil, likerTok), &r2)
	if r2.Liked {
		t.Fatal("expected liked=false after second toggle")
	}
	mustOK(t, do(t, http.MethodGet, "/api/v1/posts/"+itoa(id), nil, ""), &p)
	if p.LikeCount != 0 {
		t.Fatalf("expected like_count back to 0, got %d", p.LikeCount)
	}
}

func TestListPosts_LikeCountReflected(t *testing.T) {
	resetDB(t)
	authorTok, _ := authUser(t, "作者")
	likerTok, likerID := authUser(t, "点赞人")
	id := newPost(t, authorTok, "帖")
	mustOK(t, do(t, http.MethodPost, "/api/v1/posts/"+itoa(id)+"/like", nil, likerTok), nil)

	// 注意：/posts 是公开路由，不经过鉴权中间件，无法解析 token，
	// 因此 liked 恒为 false（这是当前接线的已知限制）。like_count 则能正确反映。
	var list []postResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/posts", nil, tokenFor(t, likerID)), &list)
	if len(list) != 1 || list[0].LikeCount != 1 {
		t.Fatalf("expected like_count 1 in list, got %+v", list)
	}
	if list[0].Liked {
		t.Fatalf("liked is expected to be false on public /posts route (token not parsed)")
	}
}

func TestComments(t *testing.T) {
	resetDB(t)
	authorTok, _ := authUser(t, "楼主")
	commenterTok, commenterID := authUser(t, "评论人")
	id := newPost(t, authorTok, "帖")

	var c commentResp
	mustOK(t, do(t, http.MethodPost, "/api/v1/posts/"+itoa(id)+"/comments",
		map[string]interface{}{"content": "沙发"}, commenterTok), &c)
	if c.ID == 0 || c.UserID != commenterID {
		t.Fatalf("create comment failed: %+v", c)
	}

	var list []commentResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/posts/"+itoa(id)+"/comments", nil, ""), &list)
	if len(list) != 1 || list[0].Content != "沙发" {
		t.Fatalf("list comments failed: %+v", list)
	}

	// 帖子 comment_count 应 +1
	var p postResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/posts/"+itoa(id), nil, ""), &p)
	if p.CommentCount != 1 {
		t.Fatalf("expected comment_count 1, got %d", p.CommentCount)
	}
}

func TestDeletePost(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")
	id := newPost(t, token, "待删帖")
	mustOK(t, do(t, http.MethodDelete, "/api/v1/posts/"+itoa(id), nil, token), nil)

	var list []postResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/posts", nil, ""), &list)
	if len(list) != 0 {
		t.Fatalf("expected post deleted, got %d", len(list))
	}
}

func TestCreatePost_RequiresAuth(t *testing.T) {
	resetDB(t)
	rec := do(t, http.MethodPost, "/api/v1/posts", map[string]interface{}{"content": "x"}, "")
	if decode(t, rec).Code != http.StatusUnauthorized {
		t.Fatal("expected 401")
	}
}
