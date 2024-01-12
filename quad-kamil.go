package piscine

import "fmt"

func QuadA(x, y int) {
	var i, j, row, col int

	row = x
	col = y

	for i = 0; i < row; i++ {
		for j = 0; j < col; j++ {
			if (i == 0 && j == 0) || (j == col-1 && i >= row-1) {
				fmt.Print("o")
			}
			if i == 0 || i == row-1 || j == 0 || j == col-1 {
				fmt.Print("* ")
			} else {
				fmt.Print("  ")
			}
		}
		fmt.Println()
	}
}
