# Sudoku Solver in Go (Backtracking Approach)

## Overview
This project implements a solver for the standard 9×9 Sudoku puzzle using a recursive backtracking algorithm. The solver accepts a partially filled Sudoku grid as command-line input, where empty cells are represented by the `.` character.

The program validates the input, attempts to complete the puzzle while respecting all Sudoku rules, and prints the solved grid if a valid solution exists. If the input is invalid or the puzzle has no solution, the program outputs `Error`.

The implementation is written in Go and relies solely on the Go standard library.

---

## Problem Description
Sudoku is a logic-based puzzle played on a 9×9 grid divided into nine 3×3 subgrids. The objective is to fill the grid with digits from 1 to 9 such that:
- Each digit appears exactly once in every row,
- Each digit appears exactly once in every column,
- Each digit appears exactly once in every 3×3 subgrid.

Some cells are initially empty, and the challenge is to determine whether the puzzle can be completed consistently.

---

## Algorithmic Approach
The solver uses a recursive backtracking strategy. The algorithm scans the grid to locate the first empty cell and then attempts to place each digit from 1 to 9 in that position.

For each attempted placement, the algorithm checks whether the digit violates any Sudoku constraints in the corresponding row, column, or 3×3 subgrid. If the placement is valid, the algorithm proceeds recursively to solve the remaining cells.

If no valid digit can be placed in a given cell, the algorithm backtracks by resetting the cell and trying a different value in a previous step. This process continues until either a complete solution is found or all possibilities are exhausted.

---

## Implementation Details
The Sudoku grid is represented internally as a two-dimensional slice of runes (`[][]rune`). This choice allows for straightforward character-based input handling and validation.

The program performs the following checks before and during solving:
- Ensures exactly nine rows are provided as input,
- Ensures each row contains exactly nine characters,
- Ensures only digits `1–9` or the `.` character are used,
- Ensures all placements respect Sudoku constraints.

The solver terminates successfully when no empty cells remain.

---

## Error Handling
The program prints `Error` in any of the following situations:
- The number of input arguments is incorrect,
- A row has an invalid length,
- Invalid characters are present in the input,
- The Sudoku grid violates constraints,
- No valid solution exists for the given puzzle.

---

## How to Run
Clone the repository and execute the program using the Go toolchain:

```bash
go run . ".8..7...." "..6..2.9." ".2.9.5.6." "5..1..8.." "..9...4.." "..4..8..7" ".3.4.1.2." ".7.2..5.." "....6..3."
# sudoku-solver-golang
