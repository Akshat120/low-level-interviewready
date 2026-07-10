package game

type GameResult struct {
	isOver bool
	winner string
}

func NewGameResult(isOver bool, winner string) *GameResult {
	return &GameResult{
		isOver: isOver,
		winner: winner,
	}
}

func (g *GameResult) IsOver() bool {
	return g.isOver
}

func (g *GameResult) GetWinner() string {
	return g.winner
}
