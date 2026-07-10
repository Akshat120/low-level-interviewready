package api

import (
	"fmt"

	. "github.com/Akshat120/low-level-interviewready/boards"
	. "github.com/Akshat120/low-level-interviewready/game"
)

type GameEngine struct{}

func (g *GameEngine) Start(typ string) (Board, error) {

	if typ == "TicTacToe" {
		return NewTicTacToeBoard(), nil
	}

	return nil, fmt.Errorf("Illegal Argument For Board Type!")
}

func (g *GameEngine) Move(board Board, player *Player, move *Move) error {
	if tboard, ok := board.(*TicTacToeBoard); ok {
		tboard.SetCell(player.Symbol(), move.GetCell())
		return nil
	} else {
		return fmt.Errorf("Illegal Argument For Board Type!")
	}
}

func (g *GameEngine) IsComplete(board Board) *GameResult {
	if tboard, ok := (board).(*TicTacToeBoard); ok {
		var firstChar byte = '.'

		// All Rows
		for i := range 3 {
			firstChar = tboard.GetCell(i, 0)
			for j := 1; j < 3; j++ {
				if tboard.GetCell(i, j) != firstChar {
					firstChar = '.'
					break
				}
			}
			if firstChar != '.' {
				return NewGameResult(true, string(firstChar))
			}
		}

		// All Cols
		for j := range 3 {
			firstChar := tboard.GetCell(0, j)
			for i := 1; i < 3; i++ {
				if tboard.GetCell(i, j) != firstChar {
					firstChar = '.'
					break
				}
			}
			if firstChar != '.' {
				return NewGameResult(true, string(firstChar))
			}
		}

		// Primary Diagonal
		firstChar = tboard.GetCell(0, 0)
		for i := range 3 {
			if tboard.GetCell(i, i) != firstChar {
				firstChar = '.'
				break
			}
		}
		if firstChar != '.' {
			return NewGameResult(true, string(firstChar))
		}

		// Secondary Diagonal
		firstChar = tboard.GetCell(0, 2)
		for i := range 3 {
			if tboard.GetCell(i, 2-i) != firstChar {
				firstChar = '.'
				break
			}
		}
		if firstChar != '.' {
			return NewGameResult(true, string(firstChar))
		}

		// CheckDraw
		for i := range 3 {
			for j := 0; j < 3; j++ {
				if tboard.GetCell(i, j) == '.' {
					return NewGameResult(false, "")
				}
			}
		}

		return NewGameResult(true, "DRAW")
	}

	return NewGameResult(false, "")
}

func (g *GameEngine) SuggestMove(board Board) (*Move, error) {

	if tboard, ok := (board).(*TicTacToeBoard); ok {
		for i := range 3 {
			for j := range 3 {
				if tboard.GetCell(i, j) == '.' {
					return NewMove(i, j), nil
				}
			}
		}
	}

	return nil, fmt.Errorf("Illegal Argument For Board Type!")
}

func (g *GameEngine) PrintBoard(board Board) error {

	if tboard, ok := board.(*TicTacToeBoard); ok {
		for i := range 3 {
			for j := range 3 {
				fmt.Printf("%v ", string(tboard.GetCell(i, j)))
			}
			fmt.Println()
		}
	}

	return fmt.Errorf("Illegal Argument For Board Type!")
}
