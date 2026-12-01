package ai

import (
	"math/rand/v2"

	"github.com/sboe0705/rebirth-go/internal/board"
	"github.com/sboe0705/rebirth-go/internal/hex"
)

// Random places the chip on a random allowed space.
type Random struct{}

func (Random) Name() string { return "random" }

func (Random) Choose(b *board.Board, c board.Chip, _ int, rng *rand.Rand) hex.Hex {
	free := b.FreeSpaces(c.Piece)
	return free[rng.IntN(len(free))]
}
