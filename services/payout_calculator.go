package services

import (
	"math"

	"insurance-claims-api/models"
)

const defaultHealthCoverageRate = 0.80

// PayoutCalculator задаёт стратегию расчёта страховой выплаты по полису
type PayoutCalculator interface {
	Calculate(policy models.Policy, claimedAmount float64) float64
}

// AutoPayoutCalculator считает выплату по авто с безусловной франшизой
type AutoPayoutCalculator struct{}

func (AutoPayoutCalculator) Calculate(policy models.Policy, claimedAmount float64) float64 {
	payout := claimedAmount - policy.Deductible
	return clampPayout(payout, claimedAmount, policy.CoverageLimit)
}

// HealthPayoutCalculator считает выплату по ДМС: после вычета франшизы покрывает заданную долю
type HealthPayoutCalculator struct {
	CoverageRate float64
}

// NewHealthPayoutCalculator создаёт стратегию расчёта для медстраховки
func NewHealthPayoutCalculator(coverageRate float64) HealthPayoutCalculator {
	if coverageRate <= 0 || coverageRate > 1 {
		coverageRate = defaultHealthCoverageRate
	}
	return HealthPayoutCalculator{CoverageRate: coverageRate}
}

func (c HealthPayoutCalculator) Calculate(policy models.Policy, claimedAmount float64) float64 {
	rate := c.CoverageRate
	if rate <= 0 || rate > 1 {
		rate = defaultHealthCoverageRate
	}
	afterDeductible := claimedAmount - policy.Deductible
	if afterDeductible <= 0 {
		return 0
	}
	return clampPayout(afterDeductible*rate, claimedAmount, policy.CoverageLimit)
}

// PropertyPayoutCalculator считает выплату по имуществу с условной франшизой:
// если ущерб не больше франшизы, выплата 0, иначе возмещается ущерб до лимита покрытия
type PropertyPayoutCalculator struct{}

func (PropertyPayoutCalculator) Calculate(policy models.Policy, claimedAmount float64) float64 {
	if claimedAmount <= policy.Deductible {
		return 0
	}
	return clampPayout(claimedAmount, claimedAmount, policy.CoverageLimit)
}

// DefaultPayoutCalculators собирает стандартные стратегии для всех типов полисов
func DefaultPayoutCalculators() map[models.PolicyType]PayoutCalculator {
	return map[models.PolicyType]PayoutCalculator{
		models.PolicyTypeAuto:     AutoPayoutCalculator{},
		models.PolicyTypeHealth:   NewHealthPayoutCalculator(defaultHealthCoverageRate),
		models.PolicyTypeProperty: PropertyPayoutCalculator{},
	}
}

func clampPayout(payout, claimedAmount, coverageLimit float64) float64 {
	if payout <= 0 {
		return 0
	}
	if payout > claimedAmount {
		payout = claimedAmount
	}
	if payout > coverageLimit {
		payout = coverageLimit
	}
	return math.Round(payout*100) / 100
}
