package piscine

import "fmt"

func QuadD(x, y int) {
	var i, j, row, col int

	col = x
	row = y

	for i = 0; i < row; i++ {
		for j = 0; j < col; j++ {

			if i == 0 && j == 0 {

				//top left
				fmt.Print("A")

			} else if (j == col-1 && j != 0) && (i == row-1 && i != 0) {
				//bottom right
				fmt.Print("C")
				// fmt.Printf("\nj is:%v\ni is: %v", i, j)

			} else if i == row-1 && j == 0 {
				//bottom left
				fmt.Print("A")

			} else if i == 0 && j == col-1 {
				//top right
				fmt.Print("C")

			} else if i == 0 || i == row-1 {
				//top and bottom walls
				fmt.Print("B")

			} else if j == 0 || j == col-1 {
				//left & right walls
				fmt.Print("B")

			} else {
				//imside of square
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
