package services

import (
	"errors"
	"sync"
)

type Claim struct {
	ID           int     `json:"id"`
	PolicyNumber string  `json:"policyNumber"`
	HolderName   string  `json:"holderName"`
	Amount       float64 `json:"amount"`
	Status       string  `json:"status"`
	Description  string  `json:"description"`
}

var (
	mu     sync.Mutex
	nextID = 4
	claims = []Claim{
		{
			ID:           1,
			PolicyNumber: "POL-2026-001",
			HolderName:   "Айдархан Абдурахман",
			Amount:       150000,
			Status:       "submitted",
			Description:  "Повреждение бампера при ДТП",
		},
		{
			ID:           2,
			PolicyNumber: "POL-2026-002",
			HolderName:   "Алексей Лукьянов",
			Amount:       85000,
			Status:       "under_review",
			Description:  "Залив квартиры соседями",
		},
		{
			ID:           3,
			PolicyNumber: "POL-2026-003",
			HolderName:   "Попов Дмитрий",
			Amount:       320000,
			Status:       "approved",
			Description:  "Страховой случай",
		},
	}
)

func GetAllClaims(status string) []Claim {
	mu.Lock()
	defer mu.Unlock()

	result := make([]Claim, 0)
	for _, c := range claims {
		if status != "" && c.Status != status {
			continue
		}
		result = append(result, c)
	}
	return result
}

func GetClaimByID(id int) (Claim, bool) {
	mu.Lock()
	defer mu.Unlock()

	for _, c := range claims {
		if c.ID == id {
			return c, true
		}
	}
	return Claim{}, false
}

func CreateClaim(input Claim) (Claim, error) {
	if input.PolicyNumber == "" || input.HolderName == "" {
		return Claim{}, errors.New("policyNumber and holderName are required")
	}
	if input.Amount <= 0 {
		return Claim{}, errors.New("amount must be greater than zero")
	}

	mu.Lock()
	defer mu.Unlock()

	input.ID = nextID
	nextID++
	if input.Status == "" {
		input.Status = "submitted"
	}

	claims = append(claims, input)
	return input, nil
}

func UpdateClaimStatus(id int, status string) (Claim, error) {
	if status != "submitted" && status != "under_review" && status != "approved" && status != "rejected" && status != "paid" {
		return Claim{}, errors.New("invalid claim status")
	}

	mu.Lock()
	defer mu.Unlock()

	for i := range claims {
		if claims[i].ID == id {
			claims[i].Status = status
			return claims[i], nil
		}
	}
	return Claim{}, errors.New("not found")
}

func DeleteClaim(id int) bool {
	mu.Lock()
	defer mu.Unlock()

	for i, c := range claims {
		if c.ID == id {
			claims = append(claims[:i], claims[i+1:]...)
			return true
		}
	}
	return false
}
