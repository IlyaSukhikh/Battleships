package game

// DirectionsAll contains all 8 surrounding cells (orthogonal + diagonal)
// Used for ship placement validation and hit detection
var DirectionsAll = []Point{
	{-1, -1}, {-1, 0}, {-1, 1},
	{0, -1} /* center */, {0, 1},
	{1, -1}, {1, 0}, {1, 1},
}

// IsValidPoint checks if a point is within board boundaries
func IsValidPoint(p Point) bool {
	return p.Row >= 0 && p.Row < BoardSize &&
		p.Col >= 0 && p.Col < BoardSize
}
