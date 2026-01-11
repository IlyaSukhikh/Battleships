package game

import (
	"errors"
)

// ==================== Enums ====================

type Cell int

const (
	CellEmpty Cell = iota
	CellShip
	CellHit
	CellMiss
	CellDead
)

type Orientation int

const (
	Horizontal Orientation = iota
	Vertical
)

type GamePhase int

const (
	PhaseSetup GamePhase = iota
	PhaseConnecting
	PhaseMyTurn
	PhaseEnemyTurn
	PhaseGameOver
)

type TurnState int

const (
	MyTurn TurnState = iota
	EnemyTurn
	GameOver
)

type ShotResult string

const (
	ShotMiss    ShotResult = "miss"
	ShotHit     ShotResult = "hit"
	ShotSunk    ShotResult = "sunk"
	ShotInvalid ShotResult = "invalid"
)

type Point struct {
	Row, Col int
}

type Ship struct {
	Hits   int
	Points []Point
	Dead   bool
}

type Game struct {
	// Core game state
	MyBoard   *Board
	EnemyGrid *EnemyGrid
	Phase     GamePhase

	CurrentTurn TurnState

	// End state
	IsWinner       bool
	GameOverReason string
}

func NewGame() *Game {
	return &Game{
		EnemyGrid: NewEnemyGrid(),
	}
}

var (
	ErrBoardNotReady      = errors.New("board setup not complete")
	ErrInvalidCoordinate  = errors.New("coordinate out of bounds")
	ErrCellOccupied       = errors.New("cell already occupied")
	ErrShipOverlap        = errors.New("ships cannot touch")
	ErrInvalidOrientation = errors.New("invalid ship orientation")
	ErrFleetIncomplete    = errors.New("not all ships placed")
	ErrBoardSealed        = errors.New("board already finalized, cannot modify")
	ErrWrongPhase         = errors.New("operation not allowed in current phase")
	ErrAlreadyFired       = errors.New("already fired at this coordinate")
)
