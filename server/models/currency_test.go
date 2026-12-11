package models

import "testing"

func TestNormalizeCurrency(t *testing.T) {
	cases := []struct {
		in    string
		want  string
		valid bool
	}{
		{"EUR", "EUR", true},
		{" eur ", "EUR", true},
		{"Euros (EUR)", "EUR", true},
		{"US dollars (USD)", "USD", true},
		{"Indian rupees (INR) ", "INR", true},
		{"", "", false},
		{"XYZ", "XYZ", false},
		{"Something (ABCD)", "ABCD", false},
	}
	for _, c := range cases {
		got, ok := NormalizeCurrency(c.in)
		if got != c.want || ok != c.valid {
			t.Errorf("NormalizeCurrency(%q) = %q, %v; want %q, %v", c.in, got, ok, c.want, c.valid)
		}
	}
}
