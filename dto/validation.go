package dto

import (
	"math"
	"net/mail"
	"sort"
	"strings"
	"time"
)

// DateLayout - формат даты для JSON-полей типа DATE (YYYY-MM-DD)
const DateLayout = "2006-01-02"

// maxNumericAmount - потолок для колонки NUMERIC(14, 2) в PostgreSQL
const maxNumericAmount = 999999999999.99

// ValidationErrors хранит ошибки валидации в виде «поле -> причина»
type ValidationErrors map[string]string

func (e ValidationErrors) Error() string {
	if len(e) == 0 {
		return ""
	}
	keys := make([]string, 0, len(e))
	for k := range e {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+": "+e[k])
	}
	return strings.Join(parts, "; ")
}

func (e ValidationErrors) result() error {
	if len(e) == 0 {
		return nil
	}
	return e
}

func validateEmail(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "is required"
	}
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed {
		return "must be a valid email address"
	}
	_, domain, ok := strings.Cut(addr.Address, "@")
	if !ok || domain == "" || !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "must be a valid email address"
	}
	return ""
}

func parseDate(raw string) (time.Time, string) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, "is required"
	}
	parsed, err := time.Parse(DateLayout, trimmed)
	if err != nil {
		return time.Time{}, "must use YYYY-MM-DD format"
	}
	return parsed, ""
}

func validateAmount(value float64, allowZero bool) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "must be a finite number"
	}
	if allowZero {
		if value < 0 {
			return "must be greater than or equal to 0"
		}
	} else if value <= 0 {
		return "must be greater than 0"
	}
	if value > maxNumericAmount {
		return "exceeds maximum allowed amount"
	}
	scaled := value * 100
	if math.Abs(scaled-math.Round(scaled)) > 1e-6 {
		return "must have at most 2 decimal places"
	}
	return ""
}
