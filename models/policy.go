package models

import "time"

// PolicyType - вид страхового полиса
type PolicyType string

const (
	PolicyTypeAuto     PolicyType = "auto"
	PolicyTypeHealth   PolicyType = "health"
	PolicyTypeProperty PolicyType = "property"
)

func (t PolicyType) IsValid() bool {
	switch t {
	case PolicyTypeAuto, PolicyTypeHealth, PolicyTypeProperty:
		return true
	default:
		return false
	}
}

// PolicyStatus - текущий статус полиса
type PolicyStatus string

const (
	PolicyStatusActive    PolicyStatus = "active"
	PolicyStatusExpired   PolicyStatus = "expired"
	PolicyStatusCancelled PolicyStatus = "cancelled"
)

func (s PolicyStatus) IsValid() bool {
	switch s {
	case PolicyStatusActive, PolicyStatusExpired, PolicyStatusCancelled:
		return true
	default:
		return false
	}
}

// Policy - строка из таблицы policies
type Policy struct {
	ID            int64
	UserID        int64
	PolicyNumber  string
	Type          PolicyType
	CoverageLimit float64
	Deductible    float64
	ValidFrom     time.Time
	ValidTo       time.Time
	Status        PolicyStatus
}
