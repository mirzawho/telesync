// Package phone contains digit normalization shared by Telegram login entry points.
package phone

import "strings"

// ASCIIDigits converts Persian digits to ASCII and preserves all other characters.
func ASCIIDigits(value string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '۰':
			return '0'
		case '۱':
			return '1'
		case '۲':
			return '2'
		case '۳':
			return '3'
		case '۴':
			return '4'
		case '۵':
			return '5'
		case '۶':
			return '6'
		case '۷':
			return '7'
		case '۸':
			return '8'
		case '۹':
			return '9'
		default:
			return r
		}
	}, value)
}
