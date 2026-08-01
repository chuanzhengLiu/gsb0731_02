package handler

import (
	"net/http"
	"testing"
)

type speciesResp struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Family    string `json:"family"`
	Category  string `json:"category"`
	IsCustom  bool   `json:"is_custom"`
	WaterDays int    `json:"water_days"`
}

func TestListSpecies(t *testing.T) {
	resetDB(t)
	// 参考数据 10 条，公开无需鉴权
	rec := do(t, http.MethodGet, "/api/v1/species", nil, "")
	var list []speciesResp
	mustOK(t, rec, &list)
	if len(list) != 10 {
		t.Fatalf("expected 10 seed species, got %d", len(list))
	}
	// 中文未乱码（回归编码修复）
	found := false
	for _, s := range list {
		if s.Name == "吉娃娃" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected 吉娃娃 in list, got %+v", list)
	}
}

func TestListSpecies_Search(t *testing.T) {
	resetDB(t)
	rec := do(t, http.MethodGet, "/api/v1/species?search=玉露", nil, "")
	var list []speciesResp
	mustOK(t, rec, &list)
	if len(list) != 1 || list[0].Name != "玉露" {
		t.Fatalf("search 玉露 failed: %+v", list)
	}
}

func TestListSpecies_Paging(t *testing.T) {
	resetDB(t)
	rec := do(t, http.MethodGet, "/api/v1/species?page=1&size=3", nil, "")
	var list []speciesResp
	mustOK(t, rec, &list)
	if len(list) != 3 {
		t.Fatalf("expected page size 3, got %d", len(list))
	}
}

func TestGetSpecies(t *testing.T) {
	resetDB(t)
	rec := do(t, http.MethodGet, "/api/v1/species/1", nil, "")
	var s speciesResp
	mustOK(t, rec, &s)
	if s.ID != 1 || s.Name == "" {
		t.Fatalf("get species 1 failed: %+v", s)
	}
}

func TestGetSpecies_BadID(t *testing.T) {
	resetDB(t)
	rec := do(t, http.MethodGet, "/api/v1/species/abc", nil, "")
	r := decode(t, rec)
	if r.Code == 0 {
		t.Fatalf("expected error for non-numeric id")
	}
}

func TestGetSpecies_NotFound(t *testing.T) {
	resetDB(t)
	rec := do(t, http.MethodGet, "/api/v1/species/99999", nil, "")
	r := decode(t, rec)
	if r.Code == 0 {
		t.Fatalf("expected error for missing species")
	}
}

func TestCreateCustomSpecies(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")
	rec := do(t, http.MethodPost, "/api/v1/species/custom", map[string]interface{}{
		"name":       "我的杂交",
		"family":     "景天科",
		"water_days": 9,
	}, token)
	var s speciesResp
	mustOK(t, rec, &s)
	if s.ID == 0 || !s.IsCustom {
		t.Fatalf("custom species should be created & is_custom=true: %+v", s)
	}
	// 自定义品种不应出现在公开列表（is_custom=FALSE 过滤）
	rec2 := do(t, http.MethodGet, "/api/v1/species", nil, "")
	var list []speciesResp
	mustOK(t, rec2, &list)
	if len(list) != 10 {
		t.Fatalf("custom species leaked into public list: %d", len(list))
	}
}

func TestCreateCustomSpecies_RequiresAuth(t *testing.T) {
	resetDB(t)
	rec := do(t, http.MethodPost, "/api/v1/species/custom", map[string]interface{}{"name": "x"}, "")
	r := decode(t, rec)
	if r.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", r.Code)
	}
}
