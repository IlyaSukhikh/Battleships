package cli

import (
	"battleships/internal/game"
	"fmt"
	"io"
)

type Renderer struct {
	out io.Writer
}

func NewRenderer(ir *InputReader) Renderer {
	return Renderer{ir.writer}
}

func (r *Renderer) RenderBoard(board *game.Board) {
	gr := NewGridRenderer()
	output := gr.RenderGrid(func(row, col int) string {
		return r.getCellSymbol(board.Cells[row][col])
	})
	fmt.Fprint(r.out, "\n"+output)
}

func (r *Renderer) RenderEnemyGrid(grid *game.EnemyGrid) {
	gr := NewGridRenderer()
	output := gr.RenderGrid(func(row, col int) string {
		return r.getEnemyCellSymbol(grid.Cells[row][col])
	})
	fmt.Fprint(r.out, output)
}

// getCellSymbol returns the display symbol for a board cell
func (r *Renderer) getCellSymbol(cell game.Cell) string {
	switch cell {
	case game.CellEmpty:
		return "    "
	case game.CellShip:
		return " 🚢 "
	case game.CellMiss:
		return " ⊘ "
	case game.CellHit:
		return " 💥 "
	case game.CellDead:
		return " 💀 "
	default:
		return " ❓ " // Unknown cell type - graceful degradation
	}
}

// getEnemyCellSymbol returns the display symbol for an enemy grid cell
func (r *Renderer) getEnemyCellSymbol(cell game.EnemyCell) string {
	switch cell {
	case game.EnemyCellUnknown:
		return "    "
	case game.EnemyCellMiss:
		return " 💧 "
	case game.EnemyCellHit:
		return " 💥 "
	case game.EnemyCellSunk:
		return " 💀 "
	case game.EnemyCellAdjacent:
		return " 🟧 "
	default:
		return " ❓ " // Unknown cell type - graceful degradation
	}
}
