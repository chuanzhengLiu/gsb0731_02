package handler

import (
	"net/http"
	"testing"
)

type diagRuleResp struct {
	ID       int64  `json:"id"`
	Symptom  string `json:"symptom"`
	Keywords string `json:"keywords"`
	Severity string `json:"severity"`
}

func TestListDiagnosisRules(t *testing.T) {
	resetDB(t)
	var list []diagRuleResp
	mustOK(t, do(t, http.MethodGet, "/api/v1/diagnosis/rules", nil, ""), &list)
	if len(list) != 7 {
		t.Fatalf("expected 7 seed rules, got %d", len(list))
	}
}

func TestDiagnose_SingleSymptom_LikePath(t *testing.T) {
	resetDB(t)
	// symptom 字符串走 SQL LIKE 路径；中文匹配（回归编码修复）
	var list []diagRuleResp
	mustOK(t, do(t, http.MethodPost, "/api/v1/diagnosis",
		map[string]interface{}{"symptom": "黑腐"}, ""), &list)
	if len(list) != 1 || list[0].Symptom != "黑腐" {
		t.Fatalf("single symptom LIKE failed: %+v", list)
	}
}

func TestDiagnose_MultiSymptom(t *testing.T) {
	resetDB(t)
	var list []diagRuleResp
	mustOK(t, do(t, http.MethodPost, "/api/v1/diagnosis",
		map[string]interface{}{"symptoms": []string{"叶子化水透明", "徒长拔高"}}, ""), &list)
	if len(list) != 2 {
		t.Fatalf("expected 2 matched rules, got %d: %+v", len(list), list)
	}
}

func TestDiagnose_MultiSymptom_Dedup(t *testing.T) {
	resetDB(t)
	// 单个症状命中同一规则的多个关键词（化水/透明/软烂），应只返回 1 条（回归去重修复）
	var list []diagRuleResp
	mustOK(t, do(t, http.MethodPost, "/api/v1/diagnosis",
		map[string]interface{}{"symptoms": []string{"化水透明软烂"}}, ""), &list)
	if len(list) != 1 {
		t.Fatalf("expected dedup to 1 rule, got %d: %+v", len(list), list)
	}
}
