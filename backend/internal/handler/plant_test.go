package handler

import (
	"net/http"
	"testing"
)

type plantResp struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	SpeciesID   *int64 `json:"species_id"`
	SpeciesName string `json:"species_name"`
	AcquiredAt  string `json:"acquired_at"`
	Status      string `json:"status"`
}

// createPlant 发起建植物请求并返回创建后的实体。
func createPlant(t *testing.T, token string, body map[string]interface{}) plantResp {
	t.Helper()
	rec := do(t, http.MethodPost, "/api/v1/plants", body, token)
	var p plantResp
	mustOK(t, rec, &p)
	if p.ID == 0 {
		t.Fatalf("plant not created: %+v", p)
	}
	return p
}

func TestCreatePlant_WithDate(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")
	p := createPlant(t, token, map[string]interface{}{
		"name":        "新桃蛋",
		"species_id":  5,
		"acquired_at": "2026-07-01",
		"status":      "healthy",
	})
	if p.AcquiredAt != "2026-07-01" {
		t.Fatalf("acquired_at round-trip failed: %q", p.AcquiredAt)
	}
	if p.SpeciesName != "桃蛋" {
		t.Fatalf("species_name should be filled from species: %q", p.SpeciesName)
	}
}

func TestCreatePlant_EmptyDate(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")
	p := createPlant(t, token, map[string]interface{}{
		"name":        "无日期",
		"species_id":  2,
		"acquired_at": "",
	})
	if p.AcquiredAt == "" {
		t.Fatalf("empty acquired_at should default to today, got empty")
	}
}

func TestCreatePlant_RequiresAuth(t *testing.T) {
	resetDB(t)
	rec := do(t, http.MethodPost, "/api/v1/plants", map[string]interface{}{"name": "x"}, "")
	if decode(t, rec).Code != http.StatusUnauthorized {
		t.Fatal("expected 401")
	}
}

func TestListPlants_AndStatusFilter(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")
	createPlant(t, token, map[string]interface{}{"name": "健康1", "species_id": 1, "status": "healthy"})
	createPlant(t, token, map[string]interface{}{"name": "生病1", "species_id": 1, "status": "sick"})

	var all []plantResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/plants", nil, token), &all)
	if len(all) != 2 {
		t.Fatalf("expected 2 plants, got %d", len(all))
	}

	var sick []plantResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/plants?status=sick", nil, token), &sick)
	if len(sick) != 1 || sick[0].Status != "sick" {
		t.Fatalf("status filter failed: %+v", sick)
	}
}

func TestGetPlant_OwnershipIsolation(t *testing.T) {
	resetDB(t)
	tokenA, _ := authUser(t, "A")
	tokenB, _ := authUser(t, "B")
	p := createPlant(t, tokenA, map[string]interface{}{"name": "A的植物", "species_id": 1})

	// 本人可取
	var got plantResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/plants/"+itoa(p.ID), nil, tokenA), &got)
	if got.ID != p.ID {
		t.Fatalf("owner cannot get own plant")
	}
	// 他人取不到
	rec := do(t, http.MethodGet, "/api/v1/plants/"+itoa(p.ID), nil, tokenB)
	if decode(t, rec).Code == 0 {
		t.Fatalf("user B should not access user A's plant")
	}
}

func TestUpdatePlant(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")
	p := createPlant(t, token, map[string]interface{}{"name": "旧名", "species_id": 1})

	rec := do(t, http.MethodPut, "/api/v1/plants/"+itoa(p.ID), map[string]interface{}{
		"name": "新名", "status": "dormant",
	}, token)
	mustOK(t, rec, nil)

	var got plantResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/plants/"+itoa(p.ID), nil, token), &got)
	if got.Name != "新名" || got.Status != "dormant" {
		t.Fatalf("update not applied: %+v", got)
	}
}

func TestDeletePlant(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")
	p := createPlant(t, token, map[string]interface{}{"name": "待删", "species_id": 1})

	mustOK(t, do(t, http.MethodDelete, "/api/v1/plants/"+itoa(p.ID), nil, token), nil)

	var list []plantResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/plants", nil, token), &list)
	if len(list) != 0 {
		t.Fatalf("expected plant deleted, still %d", len(list))
	}
}
