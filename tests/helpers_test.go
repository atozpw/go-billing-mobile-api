package tests

import (
	"testing"

	"github.com/atozpw/go-billing-mobile-api/helpers"
)

func TestCurrencyFormat(t *testing.T) {
	if got := helpers.CurrencyFormat(0); got != "0" {
		t.Fatalf("expected 0, got %q", got)
	}
	if got := helpers.CurrencyFormat(53000); got != "53,000" {
		t.Fatalf("expected 53,000, got %q", got)
	}
	if got := helpers.CurrencyFormat(1250500); got != "1,250,500" {
		t.Fatalf("expected 1,250,500, got %q", got)
	}
}

func TestNumberToWords(t *testing.T) {
	tests := []struct {
		num  int
		want string
	}{
		{1, "Satu"},
		{11, "Sebelas"},
		{15, "Lima Belas"},
		{100, "Seratus"},
		{1250, "Seribu Dua Ratus Lima Puluh"},
		{53000, "Lima Puluh Tiga Ribu"},
		{1000000, "Satu Juta"},
	}

	for _, tc := range tests {
		if got := helpers.NumberToWords(tc.num); got != tc.want {
			t.Fatalf("NumberToWords(%d) = %q, want %q", tc.num, got, tc.want)
		}
	}
}

func TestRandomCode(t *testing.T) {
	code := helpers.RandomCode(6)
	if len(code) != 6 {
		t.Fatalf("expected length 6, got %d (%q)", len(code), code)
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			t.Fatalf("expected digits only, got %q", code)
		}
	}
}
