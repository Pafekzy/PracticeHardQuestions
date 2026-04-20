package eightqueens

import "github.com/01-edu/z01"

// (1) EightQueens starts
func EightQueens() {
	var queenRowByColumn [8]int
	solveColumn(queenRowByColumn, 0)
}

// (2) solveColumn begins recursion
//func solveColumn(queenRowByColumn [8]int, currentColumn int) { to get the whole 92 solutions
func solveColumn(queenRowByColumn [8]int, currentColumn int) bool {


	// (3) if column == 8 → success
	if currentColumn == 8 {
		// (4) print solution
		printSolution(queenRowByColumn)
		// return to get the whole 92 solutions
		return true
	}

	// (5) try rows
	for candidateRow := 0; candidateRow < 8; candidateRow++ {

		// (6) check safety
		if isPositionSafe(queenRowByColumn, currentColumn, candidateRow) {

			// (7) place queen
			queenRowByColumn[currentColumn] = candidateRow

			// (8) recurse deeper
			if solveColumn(queenRowByColumn, currentColumn+1){
				return true
			}
			// solveColumn(queenRowByColumn, currentColumn+1) to get the whole 92 solutions

			// backtrack → continue searching (implicit via loop)
		}
	}
	return false
}

// (6c) same row?  (part of safety check)
func isPositionSafe(queenRowByColumn [8]int, currentColumn, candidateRow int) bool {
	for previousColumn := 0; previousColumn < currentColumn; previousColumn++ {

		if queenRowByColumn[previousColumn] == candidateRow {
			return false
		}

		// (6d) diagonal?
		if absoluteValue(queenRowByColumn[previousColumn]-candidateRow) ==
			absoluteValue(previousColumn-currentColumn) {
			return false
		}
	}
	return true
}

// (6d-helper) abs()
func absoluteValue(number int) int {
	if number < 0 {
		return -number
	}
	return number
}

// (4) print solution
func printSolution(queenRowByColumn [8]int) {
	for column := 0; column < 8; column++ {
		z01.PrintRune(rune(queenRowByColumn[column] + '1'))
	}
	z01.PrintRune('\n')
}
