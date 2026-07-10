package boards

import . "github.com/Akshat120/low-level-interviewready/game"

type TicTacToeBoard struct {
	cells [3][3]byte
}

func NewTicTacToeBoard() *TicTacToeBoard {

	cells := [3][3]byte{}

	for i := range 3 {
		for j := range 3 {
			cells[i][j] = '.'
		}
	}

	return &TicTacToeBoard{
		cells: cells,
	}
}

func (t *TicTacToeBoard) GetCell(i, j int) byte {
	return t.cells[i][j]
}

func (t *TicTacToeBoard) SetCell(symbol byte, cell *Cell) {
	t.cells[cell.GetRow()][cell.GetCol()] = symbol
}
