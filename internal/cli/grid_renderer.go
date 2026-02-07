package cli

import (
	"battleships/internal/game"
	"fmt"
	"strings"
)

// GridRenderer handles rendering of game grids with common border logic
type GridRenderer struct {
	headers []string
}

// NewGridRenderer creates a new grid renderer
func NewGridRenderer() *GridRenderer {
	return &GridRenderer{
		headers: []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"},
	}
}

// RenderGrid generates grid structure, calls cellFunc for each cell symbol
func (gr *GridRenderer) RenderGrid(cellFunc func(row, col int) string) string {
	var sb strings.Builder

	// Column headers
	sb.WriteString("    ")
	for _, h := range gr.headers {
		sb.WriteString(fmt.Sprintf("  %s  ", h))
	}
	sb.WriteString("\n")

	// Top border
	gr.renderBorder(&sb, "┌", "┬", "┐")

	// Grid rows
	for i := 0; i < game.BoardSize; i++ {
		sb.WriteString(fmt.Sprintf("%2d │", i+1))

		for j := 0; j < game.BoardSize; j++ {
			sb.WriteString(cellFunc(i, j))
			if j < game.BoardSize-1 {
				sb.WriteString("│")
			}
		}
		sb.WriteString("│\n")

		if i < game.BoardSize-1 {
			gr.renderBorder(&sb, "├", "┼", "┤")
		}
	}

	// Bottom border
	gr.renderBorder(&sb, "└", "┴", "┘")

	return sb.String()
}

func (gr *GridRenderer) renderBorder(sb *strings.Builder, left, middle, right string) {
	sb.WriteString("   " + left)
	for i := 0; i < game.BoardSize; i++ {
		sb.WriteString("────")
		if i < game.BoardSize-1 {
			sb.WriteString(middle)
		}
	}
	sb.WriteString(right + "\n")
}
