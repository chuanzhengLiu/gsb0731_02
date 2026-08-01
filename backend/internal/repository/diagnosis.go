package repository

import (
	"succucare/internal/model"
)

func (r *Repositories) ListDiagnosisRules() ([]model.DiagnosisRule, error) {
	var list []model.DiagnosisRule
	err := r.DB.Select(&list, "SELECT * FROM diagnosis_rules ORDER BY id")
	return list, err
}

func (r *Repositories) SearchDiagnosis(keyword string) ([]model.DiagnosisRule, error) {
	var list []model.DiagnosisRule
	err := r.DB.Select(
		&list,
		"SELECT * FROM diagnosis_rules WHERE symptom LIKE ? OR keywords LIKE ? ORDER BY id",
		"%"+keyword+"%", "%"+keyword+"%")
	return list, err
}
