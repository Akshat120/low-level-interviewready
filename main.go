package main

import (
	"fmt"

	"github.com/Akshat120/low-level-interviewready/api"
	"github.com/Akshat120/low-level-interviewready/game"
)

func main() {
	gameEngine := api.GameEngine{}
	board, err := gameEngine.Start("TicTacToe")
	if err != nil {
		fmt.Printf("error: %v\n", err)
		return
	}

	Player := game.NewPlayer('O')
	Computer := game.NewPlayer('X')
	var GameResult *game.GameResult

	for {
		var row, col int
		fmt.Println("Player pick a move")
		fmt.Scanf("%d %d", &row, &col)
		playerMove := game.NewMove(row, col)
		gameEngine.Move(board, Player, playerMove)
		gameEngine.PrintBoard(board)

		if GameResult = gameEngine.IsComplete(board); GameResult.IsOver() {
			break
		}

		fmt.Println("Computer pick a move")
		computerMove, err := gameEngine.SuggestMove(board)
		if err != nil {
			fmt.Printf("error: %v", err)
			return
		}
		gameEngine.Move(board, Computer, computerMove)
		gameEngine.PrintBoard(board)

		if GameResult = gameEngine.IsComplete(board); GameResult.IsOver() {
			break
		}
	}

	winner := GameResult.GetWinner()

	switch winner {
	case Player.StrSymbol():
		fmt.Println("Player Wins")
	case Computer.StrSymbol():
		fmt.Println("Computer Wins")
	default:
		fmt.Println("DRAW")
	}

}
