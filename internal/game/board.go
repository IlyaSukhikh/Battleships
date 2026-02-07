package game

import (
	"fmt"
	"math/rand"
)

var Fleet = []int{4, 3, 3, 2, 2, 2, 1, 1, 1, 1}

type Board struct {
	Cells [BoardSize][BoardSize]Cell
	Ships []Ship
}

func NewBoard() Board {
	return Board{}
}

func GenerateRandomBoard() (Board, error) {

	var board = NewBoard()

	for _, size := range Fleet {

		attempts := 0
		placed := false
		for attempts < MaxAttempts {
			attempts++
			x, y := rand.Intn(BoardSize), rand.Intn(BoardSize)
			horizontal := rand.Intn(2) == 0

			if err := board.PlaceShip(x, y, size, horizontal); err == nil {
				placed = true
				break
			}
		}

		if !placed {
			return board, fmt.Errorf("fail to generate board")
		}
	}

	return board, nil
}

func (b *Board) PlaceShip(row, col, size int, horizontal bool) error {

	iterateCoordinates := func(f func(int, int, *bool)) {
		var stop = false
		for i := range size {
			if horizontal {
				f(row, col+i, &stop)
			} else {
				f(row+i, col, &stop)
			}

			if stop {
				return
			}
		}
	}

	valid := true
	iterateCoordinates(func(row, col int, stop *bool) {
		if !b.okToPlace(row, col) {
			valid = false
			*stop = true
		}
	})

	if !valid {
		return fmt.Errorf("invalid ship position")
	}

	ship := Ship{}

	iterateCoordinates(func(row, col int, _ *bool) {
		b.Cells[row][col] = CellShip
		ship.Points = append(ship.Points, Point{row, col})
	})

	b.Ships = append(b.Ships, ship)

	return nil
}

func (b *Board) ApplyEnemyShot(point Point) ShotResult {

	if !IsValidPoint(point) {
		return ShotInvalid
	}

	cell := b.Cells[point.Row][point.Col]

	switch cell {
	case CellDead, CellHit, CellMiss:
		return ShotInvalid
	case CellShip:

		ship := b.findShipAtPoint(point)

		if ship == nil {
			return ShotInvalid
		}

		b.Cells[point.Row][point.Col] = CellHit
		ship.Hits++

		if ship.Hits == len(ship.Points) { // ship is sunk

			ship.Dead = true

			for _, sPoint := range ship.Points {
				b.Cells[sPoint.Row][sPoint.Col] = CellDead
			}

			return ShotSunk
		}

		return ShotHit
	case CellEmpty:
		b.Cells[point.Row][point.Col] = CellMiss
		return ShotMiss
	}

	return ShotInvalid
}

func (b *Board) IsAllSunk() bool {
	for _, ship := range b.Ships {
		if !ship.Dead {
			return false
		}
	}

	return true
}

func (b *Board) findShipAtPoint(p Point) *Ship {
	for i := range b.Ships {
		ship := &b.Ships[i]
		for _, shipPoint := range ship.Points {
			if shipPoint.Row == p.Row && shipPoint.Col == p.Col {
				return ship
			}
		}
	}
	return nil
}

func (b *Board) okToPlace(x, y int) bool {

	if x >= BoardSize || y >= BoardSize || x < 0 || y < 0 {
		return false
	}

	for _, shift := range DirectionsAll {
		newX := x + shift.Row
		newY := y + shift.Col

		p := Point{Row: newX, Col: newY}

		if !IsValidPoint(p) {
			continue
		}

		boardValue := b.Cells[newX][newY]

		if boardValue != CellEmpty {
			return false
		}
	}

	return true
}
