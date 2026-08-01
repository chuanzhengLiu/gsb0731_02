package service

import (
	"strings"

	"succucare/internal/model"
)

func (s *Service) ListDiagnosisRules() ([]model.DiagnosisRule, error) {
	return s.Repo.ListDiagnosisRules()
}

func (s *Service) Diagnose(symptom string) ([]model.DiagnosisRule, error) {
	return s.Repo.SearchDiagnosis(symptom)
}

func (s *Service) DiagnoseByKeywords(symptoms []string) ([]model.DiagnosisRule, error) {
	all, err := s.Repo.ListDiagnosisRules()
	if err != nil {
		return nil, err
	}
	var result []model.DiagnosisRule
	for _, rule := range all {
		kws := strings.Split(rule.Keywords, ",")
		matched := false
		for _, kw := range kws {
			kw = strings.TrimSpace(kw)
			if kw == "" {
				continue
			}
			for _, sym := range symptoms {
				if strings.Contains(sym, kw) {
					matched = true
					break
				}
			}
			if matched {
				break
			}
		}
		if matched {
			result = append(result, rule)
		}
	}
	return result, nil
}
