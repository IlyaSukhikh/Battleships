package game

import (
	"errors"
)

var (
	ErrPointOutOfBounds = errors.New("point is out of bounds")
	ErrAlreadyShot      = errors.New("already shot at this point")
)

// EnemyCell represents what we know about a cell on enemy grid
type EnemyCell int

const (
	EnemyCellUnknown  EnemyCell = iota // Not yet fired
	EnemyCellMiss                      // Fired, was empty
	EnemyCellHit                       // Fired, hit a ship (not sunk yet)
	EnemyCellSunk                      // Part of a sunk ship
	EnemyCellAdjacent                  // Adjacent to sunk ship (no ship possible)
)

// DiscoveredShip represents a ship we've identified
type DiscoveredShip struct {
	Points []Point // All cells of this ship
	IsSunk bool    // Whether fully sunk
}

type EnemyGrid struct {
	Cells           [BoardSize][BoardSize]EnemyCell
	DiscoveredShips []DiscoveredShip
	SunkedShips     int
}

func NewEnemyGrid() *EnemyGrid {
	return &EnemyGrid{
		DiscoveredShips: make([]DiscoveredShip, 0),
	}
}

func (g *EnemyGrid) Shot(p Point, result ShotResult) error {
	if !g.isValidPoint(p) {
		return ErrPointOutOfBounds
	}

	if g.Cells[p.Row][p.Col] != EnemyCellUnknown {
		return ErrAlreadyShot
	}

	switch result {
	case ShotMiss:
		g.Cells[p.Row][p.Col] = EnemyCellMiss

	case ShotHit:
		g.Cells[p.Row][p.Col] = EnemyCellHit

	case ShotSunk:
		g.Cells[p.Row][p.Col] = EnemyCellHit

		shipPoints := g.findConnectedShip(p)

		g.markShipAsSunk(shipPoints)

		g.markAdjacentCells(shipPoints)

		g.DiscoveredShips = append(g.DiscoveredShips, DiscoveredShip{
			Points: shipPoints,
			IsSunk: true,
		})

	case ShotInvalid:
		return errors.New("invalid shot result")
	}

	return nil
}

func (g *EnemyGrid) IsAllSunk() bool {
	return len(g.DiscoveredShips) == len(Fleet)
}

// findConnectedShip finds all connected hits starting from sunk point
func (g *EnemyGrid) findConnectedShip(start Point) []Point {
	shipPoints := []Point{start}

	directions := []Point{
		{-1, 0}, {1, 0}, // vertical
		{0, -1}, {0, 1}, // horizontal
	}

	// Collect all connected hits in both directions
	for _, dir := range directions {
		current := Point{start.Row + dir.Row, start.Col + dir.Col}

		// Walk in this direction while finding hits
		for g.isValidPoint(current) &&
			(g.Cells[current.Row][current.Col] == EnemyCellHit) {

			shipPoints = append(shipPoints, current)
			current.Row += dir.Row
			current.Col += dir.Col
		}
	}

	return shipPoints
}

func (g *EnemyGrid) markShipAsSunk(points []Point) {
	for _, p := range points {
		g.Cells[p.Row][p.Col] = EnemyCellSunk
	}
}

func (g *EnemyGrid) markAdjacentCells(shipPoints []Point) {
	directions := []Point{
		{-1, -1}, {-1, 0}, {-1, 1},
		{0, -1} /*point*/, {0, 1},
		{1, -1}, {1, 0}, {1, 1},
	}

	for _, shipPoint := range shipPoints {
		for _, dir := range directions {
			adjPoint := Point{
				Row: shipPoint.Row + dir.Row,
				Col: shipPoint.Col + dir.Col,
			}

			if !g.isValidPoint(adjPoint) {
				continue
			}

			if g.Cells[adjPoint.Row][adjPoint.Col] == EnemyCellUnknown {
				g.Cells[adjPoint.Row][adjPoint.Col] = EnemyCellAdjacent
			}
		}
	}
}

func (g *EnemyGrid) HasFired(p Point) bool {
	if !g.isValidPoint(p) {
		return false
	}
	return g.Cells[p.Row][p.Col] != EnemyCellUnknown
}

func (g *EnemyGrid) GetCell(p Point) (EnemyCell, error) {
	if !g.isValidPoint(p) {
		return EnemyCellUnknown, ErrPointOutOfBounds
	}
	return g.Cells[p.Row][p.Col], nil
}

func (g *EnemyGrid) CountSunkShips() int {
	return len(g.DiscoveredShips)
}

func (g *EnemyGrid) isValidPoint(p Point) bool {
	return p.Row >= 0 && p.Row < BoardSize && p.Col >= 0 && p.Col < BoardSize
}
