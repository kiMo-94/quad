package piscine

import "fmt"

func QuadA(x, y int) {
	var i, j, row, col int

	col = x
	row = y

	//
	// https://www.tutorialgateway.org/go-program-to-print-hollow-rectangle-star-pattern/

	for i = 0; i < row; i++ {
		for j = 0; j < col; j++ {
			//top left				bottom right					bottom left			  top right
			if (i == 0 && j == 0) || (j == col-1 && i == row-1) || (i == row-1 && j == 0) || (i == 0 && j == col-1) {
				fmt.Print("o")

				//top and bottom walls
			} else if i == 0 || i == row-1 {
				fmt.Print("-")

				//left & right walls
			} else if j == 0 || j == col-1 {
				fmt.Print("|")
			} else {

				//imside of square
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
