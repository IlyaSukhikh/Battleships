package game

import "time"

// Board dimensions
const (
	BoardSize     = 10  // Board is 10x10 grid
	MaxAttempts   = 100 // Maximum attempts for random board generation
	MinCoordinate = 0
	MaxCoordinate = 9
)

// Network timeouts
const (
	HTTPClientTimeout  = 10 * time.Second
	HTTPReadTimeout    = 15 * time.Second
	HTTPWriteTimeout   = 15 * time.Second
	ServerStartupDelay = 100 * time.Millisecond
	HandshakeTimeout   = 5 * time.Minute
	SessionTimeout     = 5 * time.Minute
)

// Rate limiting
const (
	MaxRequestsPerSecond = 2
	IncomingShotsBuffer  = 10
)
