package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	if n < 0 {
		z01.PrintRune('-')
		if n == -9223372036854775808 {
			str := "9223372036854775808"
			for _, r := range str {
				z01.PrintRune(r)
			}
			return
		}
		n = -n
	}

	var digits []rune
	for n > 0 {
		digit := n % 10
		digits = append(digits, rune(digit)+'0')
		n = n / 10
	}

	for i := len(digits) - 1; i >= 0; i-- {
		z01.PrintRune(digits[i])
	}
}
