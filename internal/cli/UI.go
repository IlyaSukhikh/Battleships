package cli

import (
	"battleships/internal/game"
	"fmt"
	"strconv"
	"strings"
)

type BoardBuilder struct {
	io       *InputReader
	renderer Renderer
}

func NewBoardBuilder(io *InputReader) BoardBuilder {
	return BoardBuilder{io, NewRenderer(io)}
}

var ColumnMap = map[rune]int{
	// Latin uppercase
	'A': 0, 'B': 1, 'C': 2, 'D': 3, 'E': 4,
	'F': 5, 'G': 6, 'H': 7, 'I': 8, 'J': 9,

	// Cyrillic uppercase
	'А': 0, 'Б': 1, 'В': 2, 'Г': 3, 'Д': 4,
	'Е': 5, 'Ж': 6, 'З': 7, 'И': 8, 'К': 9,
}

func (builder BoardBuilder) BuildBoard() *game.Board {

	input, err := builder.io.GetInputWithPrompt("Place ships manually or generate random board? (m/r): ")
	if err != nil {
		builder.io.Print(err)
		return nil
	}

	var board *game.Board

	switch input {
	case "m":
		board, err = builder.handleManualSetup()
	case "r":
		board, err = builder.handleAutoSetup()
	default:
		break
	}

	builder.renderer.RenderBoard(board)

	var ask func() *game.Board
	ask = func() *game.Board {

		proceed, err := builder.io.GetInputWithPrompt("Save board? (y/n): ")

		if err != nil {
			return nil
		}

		switch proceed {
		case "y":
			return board
		case "n":
			return nil
		default:
			return ask()
		}
	}
	return ask()
}

func (builder *BoardBuilder) handleAutoSetup() (*game.Board, error) {

	builder.io.Print("Generating random board\n")
	board, err := game.GenerateRandomBoard()
	if err != nil {
		builder.io.Print(fmt.Errorf("Fail to gererate board ;("))
		return nil, err
	}

	return &board, nil
}

func (builder *BoardBuilder) handleManualSetup() (*game.Board, error) {

	board := game.NewBoard()

	for index, size := range game.Fleet {
		var handleShip func() bool

		handleShip = func() bool {

			point, orientation, reset, err := builder.askForShip(index, len(game.Fleet), size)

			if err != nil {
				return true
			}

			if reset {
				return false
			}

			err = board.PlaceShip(point.Row, point.Col, size, orientation == game.Horizontal)

			if err != nil {
				builder.io.Printf("Fail to place ship %s\n", err)
				return handleShip()
			}

			return true
		}

		if !handleShip() {
			return nil, nil
		}

		builder.renderer.RenderBoard(&board)
	}

	return &board, nil
}

func parseCoordinate(coord string) (game.Point, error) {

	coord = strings.ToUpper(coord)
	runes := []rune(coord)

	if len(runes) < 2 {
		return game.Point{}, fmt.Errorf("coordinate too short: %s", coord)
	}

	firstRune := runes[0]
	col, ok := ColumnMap[firstRune]
	if !ok {
		return game.Point{}, fmt.Errorf("invalid column: %c (must be A-J or А-К)", firstRune)
	}

	rowStr := string(runes[1:])
	row, err := strconv.Atoi(rowStr)
	if err != nil {
		return game.Point{}, fmt.Errorf("invalid row: %s (must be 1-10)", rowStr)
	}

	row--

	if row < 0 || row > 9 {
		return game.Point{}, fmt.Errorf("row out of range: %d (must be 1-10)", row+1)
	}

	return game.Point{Row: row, Col: col}, nil
}

func parsePlacement(input string) (game.Point, game.Orientation, error) {

	parts := strings.Fields(input)
	if len(parts) != 2 {
		return game.Point{}, 0, fmt.Errorf("expected format: <coord> <H/V> (e.g., A5 H)")
	}

	coord := strings.ToUpper(parts[0])
	orient := strings.ToUpper(parts[1])

	point, err := parseCoordinate(coord)
	if err != nil {
		return game.Point{}, 0, err
	}

	var orientation game.Orientation
	switch orient {
	case "H", "HORIZONTAL", "Г", "ГОР", "-":
		orientation = game.Horizontal
	case "V", "VERTICAL", "В", "ВЕРТ", "|":
		orientation = game.Vertical
	default:
		return game.Point{}, 0, fmt.Errorf("orientation must be H or V, got: %s", orient)
	}

	return point, orientation, nil
}

func (builder *BoardBuilder) askForShip(index, fleetSize, shipSize int) (game.Point, game.Orientation, bool, error) {
	builder.io.Printf("\n=== Ship %d/%d (size: %d cells) ===\n", index+1, fleetSize, shipSize)
	input, err := builder.io.GetInputWithPrompt("Commands: <coord> <H/V> to place, 'reset' to clear board\n")

	if err != nil {
		return game.Point{}, 0, false, err
	}

	switch input {
	case "reset", "r":
		return game.Point{}, 0, true, nil
	}

	point, orientation, err := parsePlacement(input)

	if err != nil {
		builder.io.Printf("invalid command %s\n", err)
		return builder.askForShip(index, fleetSize, shipSize)
	}

	return point, orientation, false, nil
}

func (io *InputReader) GetShotCoordinate() (game.Point, error) {
	input, err := io.GetInputWithPrompt("Enter coordinate to shoot: ")

	if err != nil {
		return game.Point{}, err
	}

	point, err := parseCoordinate(input)

	if err != nil {
		return game.Point{}, err
	}

	return point, nil
}
