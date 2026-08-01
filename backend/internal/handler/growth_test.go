package handler

import (
	"net/http"
	"testing"
	"time"
)

type growthResp struct {
	ID       int64   `json:"id"`
	PlantID  int64   `json:"plant_id"`
	Images   string  `json:"images"`
	Height   float64 `json:"height"`
	Note     string  `json:"note"`
	RecordAt string  `json:"record_at"`
}

func TestCreateAndListGrowthRecord(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")
	p := createPlant(t, token, map[string]interface{}{"name": "p", "species_id": 1})

	rec := do(t, http.MethodPost, "/api/v1/growth-records", map[string]interface{}{
		"plant_id": p.ID,
		"images":   "[\"/uploads/a.jpg\"]",
		"height":   3.5,
		"note":     "长高了",
	}, token)
	var g growthResp
	mustOK(t, rec, &g)
	if g.ID == 0 || g.RecordAt == "" {
		t.Fatalf("record_at should default to now: %+v", g)
	}

	var list []growthResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/growth-records/plant/"+itoa(p.ID), nil, token), &list)
	if len(list) != 1 || list[0].Note != "长高了" {
		t.Fatalf("list growth records failed: %+v", list)
	}
}

func TestCompareGrowthRecords(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")
	p := createPlant(t, token, map[string]interface{}{"name": "p", "species_id": 1})
	do(t, http.MethodPost, "/api/v1/growth-records", map[string]interface{}{"plant_id": p.ID, "height": 1}, token)

	now := time.Now()
	start := now.Format("2006-01-02")
	end := now.AddDate(0, 0, 1).Format("2006-01-02")
	rec := do(t, http.MethodGet,
		"/api/v1/growth-records/plant/"+itoa(p.ID)+"/compare?start="+start+"&end="+end, nil, token)
	var list []growthResp
	mustOK(t, rec, &list)
	if len(list) != 1 {
		t.Fatalf("compare should return today's record, got %d", len(list))
	}
}

func TestDeleteGrowthRecord(t *testing.T) {
	resetDB(t)
	token, _ := authUser(t, "u")
	p := createPlant(t, token, map[string]interface{}{"name": "p", "species_id": 1})
	var g growthResp
	mustOK(t, do(t, http.MethodPost, "/api/v1/growth-records",
		map[string]interface{}{"plant_id": p.ID, "height": 1}, token), &g)

	mustOK(t, do(t, http.MethodDelete, "/api/v1/growth-records/"+itoa(g.ID), nil, token), nil)

	var list []growthResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/growth-records/plant/"+itoa(p.ID), nil, token), &list)
	if len(list) != 0 {
		t.Fatalf("expected record deleted, got %d", len(list))
	}
}

func TestGrowthRecord_RequiresAuth(t *testing.T) {
	resetDB(t)
	rec := do(t, http.MethodPost, "/api/v1/growth-records", map[string]interface{}{"plant_id": 1}, "")
	if decode(t, rec).Code != http.StatusUnauthorized {
		t.Fatal("expected 401")
	}
}
