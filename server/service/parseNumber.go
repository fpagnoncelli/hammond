package service

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	notNumeric  = regexp.MustCompile(`[^\d.,-]`)
	odoDecimals = regexp.MustCompile(`[.,]\d{1,2}$`)
	separators  = strings.NewReplacer(".", "", ",", "")
)

// parseAmount reads amounts such as "1.659", "€ 1.234,50" or "$1,234.50". The
// last separator is the decimal one, unless it can only separate thousands.
func parseAmount(s string) (float32, error) {
	s = notNumeric.ReplaceAllString(s, "")
	if i := strings.LastIndexAny(s, ".,"); i >= 0 {
		repeated := strings.Count(s, s[i:i+1]) > 1
		loneComma := s[i] == ',' && len(s)-i == 4 && !strings.Contains(s, ".")
		if repeated || loneComma {
			s = separators.Replace(s)
		} else {
			s = separators.Replace(s[:i]) + "." + s[i+1:]
		}
	}
	f, err := strconv.ParseFloat(s, 32)
	return float32(f), err
}

// parseOdometer reads "12345", "12,345" and "12345.6", dropping the decimals.
func parseOdometer(s string) (int, error) {
	s = odoDecimals.ReplaceAllString(notNumeric.ReplaceAllString(s, ""), "")
	return strconv.Atoi(separators.Replace(s))
}
