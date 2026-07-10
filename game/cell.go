package game

type Cell struct {
	row, col int
}

func (c *Cell) GetRow() int {
	return c.row
}
func (c *Cell) GetCol() int {
	return c.col
}

func NewCell(row, col int) *Cell {
	return &Cell{row: row, col: col}
}
