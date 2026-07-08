package main

import "github.com/01-edu/z01"

func printQuad(x, y int, top, mid, bot string) {
	if x <= 0 || y <= 0 {
		return
	}
	draw := func(s string) {
		if x >= 1 {
			z01.PrintRune(rune(s[0]))
		}
		if x > 2 {
			for i := 0; i < x-2; i++ {
				//if width is greater than 2, print middle character x-2 times
				z01.PrintRune(rune(s[1]))
			}
		}
		if x > 1 {
			z01.PrintRune(rune(s[2]))
		}
		z01.PrintRune('\n')
	}
	if y >= 1 {
		draw(top)
	}
	if y > 2 {
		for i := 0; i < y-2; i++ {
			// if heght is greater than 2, print middle lines y-2 times
			draw(mid)
		}
	}
	if y > 1 {
		draw(bot)
	}
}

func QuadA(x, y int) {
	printQuad(x, y, "o-o", "| |", "o-o")
}

func QuadB(x, y int) {
	printQuad(x, y, "/*\\", "* *", "\\*/")
}

func QuadC(x, y int) {
	printQuad(x, y, "ABA", "B B", "CBC")
}

func QuadD(x, y int) {
	printQuad(x, y, "ABC", "B B", "ABC")
}

func QuadE(x, y int) {
	printQuad(x, y, "ABC", "B B", "CBA")
}

func main() {
	QuadA(5, 3)
	QuadB(5, 3)
	QuadC(5, 3)
	QuadD(5, 3)
	QuadE(5, 3)
}
