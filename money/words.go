// Package money writes amounts out in words for printed documents.
package money

import (
	"strconv"
	"strings"

	"go.laravel.com/numeric"
)

var thaiDigits = [...]string{"ศูนย์", "หนึ่ง", "สอง", "สาม", "สี่", "ห้า", "หก", "เจ็ด", "แปด", "เก้า"}

// thaiPlaces are the places of a six-digit group, units first. The units place has no name of its own.
var thaiPlaces = [...]string{"", "สิบ", "ร้อย", "พัน", "หมื่น", "แสน"}

// BahtText writes an amount in Thai: `หนึ่งร้อยเอ็ดบาทถ้วน`, or with satang `สิบบาทหนึ่งสตางค์`. The amount is rounded
// to two decimals first.
func BahtText(amount numeric.Decimal) string {
	baht, satang, ok := split(amount)
	if !ok {
		return figures(amount) + " บาท"
	}

	var text strings.Builder
	if baht > 0 || satang == 0 {
		text.WriteString(thaiNumber(baht, false))
		text.WriteString("บาท")
	}
	if satang == 0 {
		text.WriteString("ถ้วน")
	} else {
		text.WriteString(thaiNumber(satang, false))
		text.WriteString("สตางค์")
	}

	return text.String()
}

// thaiNumber writes n in Thai. higher says a larger group precedes n, which is what makes a trailing 1 `เอ็ด`
// (`หนึ่งล้านเอ็ด`) instead of `หนึ่ง`.
func thaiNumber(n int64, higher bool) string {
	switch {
	case n == 0 && !higher:
		return thaiDigits[0]
	case n == 0:
		return ""
	case n >= 1_000_000:
		return thaiNumber(n/1_000_000, higher) + "ล้าน" + thaiNumber(n%1_000_000, true)
	}

	digits := strconv.FormatInt(n, 10)
	var text strings.Builder
	for i, c := range digits {
		digit := int(c - '0')
		place := len(digits) - 1 - i
		if digit == 0 {
			continue
		}

		switch {
		case place == 1 && digit == 1:
		case place == 1 && digit == 2:
			text.WriteString("ยี่")
		case place == 0 && digit == 1 && (n > 1 || higher):
			text.WriteString("เอ็ด")
			continue
		default:
			text.WriteString(thaiDigits[digit])
		}
		text.WriteString(thaiPlaces[place])
	}

	return text.String()
}

var englishUnits = [...]string{
	"Zero", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten",
	"Eleven", "Twelve", "Thirteen", "Fourteen", "Fifteen", "Sixteen", "Seventeen", "Eighteen", "Nineteen",
}

var englishTens = [...]string{"", "", "Twenty", "Thirty", "Forty", "Fifty", "Sixty", "Seventy", "Eighty", "Ninety"}

// englishScales covers every group an int64 can hold, up to quintillion (10^18).
var englishScales = [...]string{"", "Thousand", "Million", "Billion", "Trillion", "Quadrillion", "Quintillion"}

// EnglishText writes an amount in English: `One Hundred Baht Only`, or with satang
// `One Thousand Two Hundred Thirty-Four Baht and Fifty Satang`. The amount is rounded to two decimals first.
func EnglishText(amount numeric.Decimal) string {
	baht, satang, ok := split(amount)
	if !ok {
		return figures(amount) + " Baht"
	}

	switch {
	case satang == 0:
		return englishNumber(baht) + " Baht Only"
	case baht == 0:
		return englishNumber(satang) + " Satang"
	default:
		return englishNumber(baht) + " Baht and " + englishNumber(satang) + " Satang"
	}
}

// englishNumber writes n in groups of three digits with no "and" inside the number.
func englishNumber(n int64) string {
	if n == 0 {
		return englishUnits[0]
	}

	var words []string
	for scale := 0; n > 0; scale++ {
		if group := n % 1000; group > 0 {
			text := englishHundreds(group)
			if englishScales[scale] != "" {
				text += " " + englishScales[scale]
			}
			words = append([]string{text}, words...)
		}
		n /= 1000
	}

	return strings.Join(words, " ")
}

// englishHundreds writes 1 to 999.
func englishHundreds(n int64) string {
	var words []string
	if n >= 100 {
		words = append(words, englishUnits[n/100], "Hundred")
		n %= 100
	}
	switch {
	case n >= 20 && n%10 > 0:
		words = append(words, englishTens[n/10]+"-"+englishUnits[n%10])
	case n >= 20:
		words = append(words, englishTens[n/10])
	case n > 0:
		words = append(words, englishUnits[n])
	}

	return strings.Join(words, " ")
}

// split returns the whole baht and the satang of an amount rounded to two decimals. Documents never carry a
// negative total, so the sign is dropped. ok is false when the baht do not fit an int64, which no stored total
// reaches.
func split(amount numeric.Decimal) (baht, satang int64, ok bool) {
	whole, fraction, _ := strings.Cut(amount.Abs().Round(2).String(), ".")
	baht, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, 0, false
	}
	satang, err = strconv.ParseInt((fraction + "00")[:2], 10, 64)

	return baht, satang, err == nil
}

// figures writes an amount too large for words as digits.
func figures(amount numeric.Decimal) string {
	return amount.Abs().Round(2).String()
}
