package game

type Move struct {
	cell *Cell
}

func (m *Move) GetCell() *Cell {
	return m.cell
}

func NewMove(row, col int) *Move {
	return &Move{
		cell: NewCell(row, col),
	}
}
