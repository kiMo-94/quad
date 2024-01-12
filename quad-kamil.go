package piscine

import "fmt"

func QuadA(x, y int) {
	var i, j, row, col int

	row = x
	col = y

	//
	// https://www.tutorialgateway.org/go-program-to-print-hollow-rectangle-star-pattern/

	for i = 0; i < row; i++ {
		for j = 0; j < col; j++ {
			//top left				bottom right					bottom left
			if (i == 0 && j == 0) || (j == col-1 && i == row-1) || (i == row-1 && j == 0) || (i == 0 && j == col-1) {
				fmt.Print("o ")
				// fmt.Print("i is:", i)
			} else if i == 0 || i == row-1 {
				fmt.Print("- ")
			} else if j == 0 || j == col-1 {
				fmt.Print("| ")
			} else {
				fmt.Print("  ")
			}
		}
		fmt.Println()
	}
}
