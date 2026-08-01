package handler

import (
	"net/http"
	"testing"
)

type propagationResp struct {
	ID          int64  `json:"id"`
	Method      string `json:"method"`
	SpeciesName string `json:"species_name"`
	StartedAt   string `json:"started_at"`
	Status      string `json:"status"`
}

func TestCreateAndListPropagation(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")

	rec := do(t, http.MethodPost, "/api/v1/propagations", map[string]interface{}{
		"method":       "leaf",
		"species_name": "桃蛋",
		"started_at":   "2026-06-15",
	}, token)
	var p propagationResp
	mustOK(t, rec, &p)
	if p.ID == 0 || p.StartedAt != "2026-06-15" {
		t.Fatalf("started_at round-trip failed: %+v", p)
	}
	if p.Status != "进行中" {
		t.Fatalf("default status should be 进行中, got %q", p.Status)
	}

	var list []propagationResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/propagations", nil, token), &list)
	if len(list) != 1 {
		t.Fatalf("expected 1 propagation, got %d", len(list))
	}
}

func TestUpdatePropagation(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")
	var p propagationResp
	mustOK(t, do(t, http.MethodPost, "/api/v1/propagations",
		map[string]interface{}{"method": "cutting", "species_name": "法师"}, token), &p)

	mustOK(t, do(t, http.MethodPut, "/api/v1/propagations/"+itoa(p.ID),
		map[string]interface{}{"method": "cutting", "species_name": "法师", "status": "已生根"}, token), nil)

	var list []propagationResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/propagations", nil, token), &list)
	if len(list) != 1 || list[0].Status != "已生根" {
		t.Fatalf("update propagation failed: %+v", list)
	}
}

func TestDeletePropagation(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")
	var p propagationResp
	mustOK(t, do(t, http.MethodPost, "/api/v1/propagations",
		map[string]interface{}{"method": "leaf", "species_name": "x"}, token), &p)

	mustOK(t, do(t, http.MethodDelete, "/api/v1/propagations/"+itoa(p.ID), nil, token), nil)

	var list []propagationResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/propagations", nil, token), &list)
	if len(list) != 0 {
		t.Fatalf("expected propagation deleted, got %d", len(list))
	}
}

func TestPropagation_RequiresAuth(t *testing.T) {
	resetDB(t)
	rec := do(t, http.MethodGet, "/api/v1/propagations", nil, "")
	if decode(t, rec).Code != http.StatusUnauthorized {
		t.Fatal("expected 401")
	}
}
