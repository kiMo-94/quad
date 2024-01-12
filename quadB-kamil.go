package piscine

import "fmt"

func QuadB(x, y int) {
	var i, j, row, col int

	col = x
	row = y

	// https://www.tutorialgateway.org/go-program-to-print-hollow-rectangle-star-pattern/

	for i = 0; i < row; i++ {
		for j = 0; j < col; j++ {

			if i == 0 && j == 0 {
				//top left
				fmt.Print("/")
			} else if j == col-1 && i == row-1 {
				//bottom right
				fmt.Print("/")
				fmt.Printf("j is:%v\ni is: %v", i, j)
			} else if i == row-1 && j == 0 {
				//bottom left
				fmt.Print("\\")
			} else if i == 0 && j == col-1 {
				//top right
				fmt.Print("\\")
			} else if i == 0 || i == row-1 {
				//top and bottom walls
				fmt.Print("*")
			} else if j == 0 || j == col-1 {
				//left & right walls
				fmt.Print("*")
			} else {
				//imside of square
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}

// ********************* Kamil *********************

// func QuadB(x, y int) {
// 	var i, j, row, col int

// 	col = x
// 	row = y

// https://www.tutorialgateway.org/go-program-to-print-hollow-rectangle-star-pattern/

// 	for i = 0; i < row; i++ {
// 		for j = 0; j < col; j++ {

// 			if i == 0 && j == 0 {
// 				//top left
// 				fmt.Print("/")
// 			} else if j == col-1 && i == row-1 {
// 				//bottom right
// 				fmt.Print("/")
// 				fmt.Printf("j is:%v\ni is: %v", i, j)
// 			} else if i == row-1 && j == 0 {
// 				//bottom left
// 				fmt.Print("\\")
// 			} else if i == 0 && j == col-1 {
// 				//top right
// 				fmt.Print("\\")
// 			} else if i == 0 || i == row-1 {
// 				//top and bottom walls
// 				fmt.Print("*")
// 			} else if j == 0 || j == col-1 {
// 				//left & right walls
// 				fmt.Print("*")
// 			} else {
// 				//imside of square
// 				fmt.Print(" ")
// 			}
// 		}
// 		fmt.Println()
// 	}
// }
