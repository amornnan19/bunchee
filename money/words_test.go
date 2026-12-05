package money_test

import (
	"testing"

	"go.laravel.com/numeric"

	"app/money"
)

func TestBahtText(t *testing.T) {
	tests := []struct {
		amount string
		want   string
	}{
		{"0", "ศูนย์บาทถ้วน"},
		{"1", "หนึ่งบาทถ้วน"},
		{"2", "สองบาทถ้วน"},
		{"10", "สิบบาทถ้วน"},
		{"11", "สิบเอ็ดบาทถ้วน"},
		{"20", "ยี่สิบบาทถ้วน"},
		{"21", "ยี่สิบเอ็ดบาทถ้วน"},
		{"31", "สามสิบเอ็ดบาทถ้วน"},
		{"101", "หนึ่งร้อยเอ็ดบาทถ้วน"},
		{"1000", "หนึ่งพันบาทถ้วน"},
		{"1000000", "หนึ่งล้านบาทถ้วน"},
		{"1000001", "หนึ่งล้านเอ็ดบาทถ้วน"},
		{"11000000", "สิบเอ็ดล้านบาทถ้วน"},
		{"1000000000000", "หนึ่งล้านล้านบาทถ้วน"},
		{"1000000000000000", "หนึ่งพันล้านล้านบาทถ้วน"},
		{"1000000000000000000", "หนึ่งล้านล้านล้านบาทถ้วน"},
		{"99999999999999999999", "99999999999999999999.00 บาท"},
		{"0.50", "ห้าสิบสตางค์"},
		{"0.01", "หนึ่งสตางค์"},
		{"0.21", "ยี่สิบเอ็ดสตางค์"},
		{"10.01", "สิบบาทหนึ่งสตางค์"},
		{"1234567.89", "หนึ่งล้านสองแสนสามหมื่นสี่พันห้าร้อยหกสิบเจ็ดบาทแปดสิบเก้าสตางค์"},
	}

	for _, tt := range tests {
		t.Run(tt.amount, func(t *testing.T) {
			if got := money.BahtText(numeric.MustParse(tt.amount)); got != tt.want {
				t.Errorf("BahtText(%s) = %q, want %q", tt.amount, got, tt.want)
			}
		})
	}
}

func TestEnglishText(t *testing.T) {
	tests := []struct {
		amount string
		want   string
	}{
		{"0", "Zero Baht Only"},
		{"1", "One Baht Only"},
		{"21", "Twenty-One Baht Only"},
		{"100", "One Hundred Baht Only"},
		{"101", "One Hundred One Baht Only"},
		{"1000000", "One Million Baht Only"},
		{"1001000", "One Million One Thousand Baht Only"},
		{"0.50", "Fifty Satang"},
		{"0.01", "One Satang"},
		{"1000000000000", "One Trillion Baht Only"},
		{"1000000000000000", "One Quadrillion Baht Only"},
		{"1000000000000000000", "One Quintillion Baht Only"},
		{"99999999999999999999", "99999999999999999999.00 Baht"},
		{"1234.50", "One Thousand Two Hundred Thirty-Four Baht and Fifty Satang"},
		{"1234567.89", "One Million Two Hundred Thirty-Four Thousand Five Hundred Sixty-Seven Baht and Eighty-Nine Satang"},
	}

	for _, tt := range tests {
		t.Run(tt.amount, func(t *testing.T) {
			if got := money.EnglishText(numeric.MustParse(tt.amount)); got != tt.want {
				t.Errorf("EnglishText(%s) = %q, want %q", tt.amount, got, tt.want)
			}
		})
	}
}

func TestWordsRoundToSatang(t *testing.T) {
	if got := money.BahtText(numeric.MustParse("1.005")); got != "หนึ่งบาทหนึ่งสตางค์" {
		t.Errorf("BahtText(1.005) = %q", got)
	}
	if got := money.EnglishText(numeric.MustParse("0.999")); got != "One Baht Only" {
		t.Errorf("EnglishText(0.999) = %q", got)
	}
}
