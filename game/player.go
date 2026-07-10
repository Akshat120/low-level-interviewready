package game

type Player struct {
	playerSymbol byte
}

func (p *Player) Symbol() byte {
	return p.playerSymbol
}

func (p *Player) StrSymbol() string {
	return string(p.playerSymbol)
}

func NewPlayer(symbol byte) *Player {
	return &Player{
		playerSymbol: symbol,
	}
}
