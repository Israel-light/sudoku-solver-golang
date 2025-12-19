package main

import (
	"fmt"
	"os"
	"unicode"
)

func main() {
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}

	board := make([][]rune, 9)

	for i := 0; i < 9; i++ {
		row := []rune(os.Args[i+1])
		if len(row) != 9 {
			fmt.Println("Error")
			return
		}
		for _, c := range row {
			if c != '.' && !unicode.IsDigit(c) {
				fmt.Println("Error")
				return
			}
		}
		board[i] = row
	}

	if !solve(board) {
		fmt.Println("Error")
		return
	}

	printBoard(board)
}

func printBoard(b [][]rune) {
	for _, row := range b {
		for i, v := range row {
			fmt.Printf("%c", v)
			if i != 8 {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
	fmt.Println() // required final blank line for piscine checker
}

func solve(b [][]rune) bool {
	row, col := findEmpty(b)
	if row == -1 {
		return true
	}
	for ch := '1'; ch <= '9'; ch++ {
		if isValid(b, row, col, ch) {
			b[row][col] = ch
			if solve(b) {
				return true
			}
			b[row][col] = '.'
		}
	}

	return false
}

func findEmpty(b [][]rune) (int, int) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if b[i][j] == '.' {
				return i, j
			}
		}
	}
	return -1, -1
}

func isValid(b [][]rune, r, c int, ch rune) bool {
	for i := 0; i < 9; i++ {
		if b[r][i] == ch || b[i][c] == ch {
			return false
		}
	}

	startRow := (r / 3) * 3
	startCol := (c / 3) * 3

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if b[startRow+i][startCol+j] == ch {
				return false
			}
		}
	}

	return true
}
