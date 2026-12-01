// Package ai chooses placements for computer players. It knows nothing
// about rendering.
package ai

import (
	"fmt"
	"math/rand/v2"

	"github.com/sboe0705/rebirth-go/internal/board"
	"github.com/sboe0705/rebirth-go/internal/hex"
)

// Strategy decides where a computer player places its chip. Strategies are
// interchangeable, so they can play against each other.
type Strategy interface {
	// Name identifies the strategy, e.g. in logs or tournament results.
	Name() string
	// Choose returns the space where player p places chip c. There must be
	// at least one allowed space (board.CanPlaceAnywhere). Random choices
	// use rng only, so a seed reproduces the moves.
	Choose(b *board.Board, c board.Chip, p int, rng *rand.Rand) hex.Hex
}

// Level is the strength of a computer player.
type Level int

const (
	Easy   Level = iota // Random
	Normal              // Greedy
	Hard                // Castellan
)

// Levels lists all levels from weakest to strongest.
var Levels = []Level{Easy, Normal, Hard}

func (l Level) String() string {
	switch l {
	case Easy:
		return "easy"
	case Normal:
		return "normal"
	case Hard:
		return "hard"
	}
	return "unknown"
}

// Strategy returns the strategy that plays on level l.
func (l Level) Strategy() Strategy {
	switch l {
	case Normal:
		return Greedy{}
	case Hard:
		return Castellan{}
	}
	return Random{}
}

// ParseLevel returns the level named s ("easy", "normal" or "hard").
func ParseLevel(s string) (Level, error) {
	for _, l := range Levels {
		if l.String() == s {
			return l, nil
		}
	}
	return 0, fmt.Errorf("unknown level %q (easy, normal or hard)", s)
}
