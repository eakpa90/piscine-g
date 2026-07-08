package piscine

import "github.com/01-edu/z01"

func DealAPackOfCards(deck []int) {
	// Player 1
	z01.PrintRune('P')
	z01.PrintRune('l')
	z01.PrintRune('a')
	z01.PrintRune('y')
	z01.PrintRune('e')
	z01.PrintRune('r')
	z01.PrintRune(' ')
	z01.PrintRune('1')
	z01.PrintRune(':')
	z01.PrintRune(' ')
	printCard(deck[0])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printCard(deck[1])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printCard(deck[2])
	z01.PrintRune('\n')

	// Player 2
	z01.PrintRune('P')
	z01.PrintRune('l')
	z01.PrintRune('a')
	z01.PrintRune('y')
	z01.PrintRune('e')
	z01.PrintRune('r')
	z01.PrintRune(' ')
	z01.PrintRune('2')
	z01.PrintRune(':')
	z01.PrintRune(' ')
	printCard(deck[3])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printCard(deck[4])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printCard(deck[5])
	z01.PrintRune('\n')

	// Player 3
	z01.PrintRune('P')
	z01.PrintRune('l')
	z01.PrintRune('a')
	z01.PrintRune('y')
	z01.PrintRune('e')
	z01.PrintRune('r')
	z01.PrintRune(' ')
	z01.PrintRune('3')
	z01.PrintRune(':')
	z01.PrintRune(' ')
	printCard(deck[6])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printCard(deck[7])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printCard(deck[8])
	z01.PrintRune('\n')

	// Player 4
	z01.PrintRune('P')
	z01.PrintRune('l')
	z01.PrintRune('a')
	z01.PrintRune('y')
	z01.PrintRune('e')
	z01.PrintRune('r')
	z01.PrintRune(' ')
	z01.PrintRune('4')
	z01.PrintRune(':')
	z01.PrintRune(' ')
	printCard(deck[9])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printCard(deck[10])
	z01.PrintRune(',')
	z01.PrintRune(' ')
	printCard(deck[11])
	z01.PrintRune('\n')
}

func printCard(n int) {
	if n == 10 {
		z01.PrintRune('1')
		z01.PrintRune('0')
	} else if n == 11 {
		z01.PrintRune('1')
		z01.PrintRune('1')
	} else if n == 12 {
		z01.PrintRune('1')
		z01.PrintRune('2')
	} else if n == 1 {
		z01.PrintRune('1')
	} else if n == 2 {
		z01.PrintRune('2')
	} else if n == 3 {
		z01.PrintRune('3')
	} else if n == 4 {
		z01.PrintRune('4')
	} else if n == 5 {
		z01.PrintRune('5')
	} else if n == 6 {
		z01.PrintRune('6')
	} else if n == 7 {
		z01.PrintRune('7')
	} else if n == 8 {
		z01.PrintRune('8')
	} else if n == 9 {
		z01.PrintRune('9')
	}
}
