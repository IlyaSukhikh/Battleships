package cli

import (
	"battleships/internal/game"
	"fmt"
	"io"
	"maps"
	"strings"
)

type Renderer struct {
	out io.Writer
}

func NewRenderer(cli *Cli) Renderer {
	return Renderer{cli.writer}
}

func (r *Renderer) RenderBoard(board *game.Board) {

	headers := maps.Keys(ColumnMap)

	var sb strings.Builder

	// Title
	sb.WriteString("\n")

	sb.WriteString("    ")
	for h := range headers {
		sb.WriteString(fmt.Sprintf("  %s  ", string(h)))
	}
	sb.WriteString("\n")

	sb.WriteString("   ┌")
	for i := range len(ColumnMap) / 2 {
		sb.WriteString("────")
		if i < len(ColumnMap)-1 {
			sb.WriteString("┬")
		}
	}
	sb.WriteString("┐\n")

	for i := range game.BoardSize {

		sb.WriteString(fmt.Sprintf("%2d │", i+1))

		for j := range game.BoardSize {
			var symbol string
			switch board.Cells[i][j] {
			case game.CellEmpty:
				symbol = "    "
			case game.CellShip:
				symbol = " 🚢 "
			case game.CellMiss:
				symbol = " ⊘ "
			case game.CellHit:
				symbol = " 💥 "
			case game.CellDead:
				symbol = " 💀 "
			default:
				panic("unkonwn board value")
			}
			sb.WriteString(symbol)

			if j < game.BoardSize-1 {
				sb.WriteString("│")
			}
		}

		sb.WriteString("│\n")

		if i < game.BoardSize-1 {
			sb.WriteString("   ├")
			for j := 0; j < game.BoardSize; j++ {
				sb.WriteString("────")
				if j < game.BoardSize-1 {
					sb.WriteString("┼")
				}
			}
			sb.WriteString("┤\n")
		}
	}

	sb.WriteString("   └")
	for i := range game.BoardSize {
		sb.WriteString("────")
		if i < game.BoardSize-1 {
			sb.WriteString("┴")
		}
	}
	sb.WriteString("┘\n")

	fmt.Fprint(r.out, sb.String())
}

func (r *Renderer) RenderEnemyGrid(grid *game.EnemyGrid) {
	headers := maps.Keys(ColumnMap)

	var sb strings.Builder

	// Title
	sb.WriteString("    ")
	for h := range headers {
		sb.WriteString(fmt.Sprintf("  %s  ", string(h)))
	}
	sb.WriteString("\n")

	sb.WriteString("   ┌")
	for i := range len(ColumnMap) / 2 {
		sb.WriteString("────")
		if i < len(ColumnMap)-1 {
			sb.WriteString("┬")
		}
	}
	sb.WriteString("┐\n")

	for i := range game.BoardSize {
		sb.WriteString(fmt.Sprintf("%2d │", i+1))

		for j := range game.BoardSize {
			var symbol string
			cell := grid.Cells[i][j]

			switch cell {
			case game.EnemyCellUnknown:
				symbol = "   "
			case game.EnemyCellMiss:
				symbol = " 💧 "
			case game.EnemyCellHit:
				symbol = " 💥 "
			case game.EnemyCellSunk:
				symbol = " 💀 "
			case game.EnemyCellAdjacent:
				symbol = " 🟧 "
			default:
				panic("unknown enemy cell value")
			}
			sb.WriteString(symbol)

			if j < game.BoardSize-1 {
				sb.WriteString("│")
			}
		}

		sb.WriteString("│\n")

		if i < game.BoardSize-1 {
			sb.WriteString("   ├")
			for j := 0; j < game.BoardSize; j++ {
				sb.WriteString("────")
				if j < game.BoardSize-1 {
					sb.WriteString("┼")
				}
			}
			sb.WriteString("┤\n")
		}
	}

	sb.WriteString("   └")
	for i := range game.BoardSize {
		sb.WriteString("────")
		if i < game.BoardSize-1 {
			sb.WriteString("┴")
		}
	}
	sb.WriteString("┘\n")

	fmt.Fprint(r.out, sb.String())
}
