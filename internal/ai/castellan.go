package ai

import (
	"math/rand/v2"

	"github.com/sboe0705/rebirth-go/internal/board"
	"github.com/sboe0705/rebirth-go/internal/hex"
)

// Castellan aims to hold as many castles as possible at game end. Like
// Greedy it rates the score after the placement, but instead of the 5 points
// per castle held right now it counts castle points twice and by outlook:
//   - a castle held with a safe lead (the free spaces around it can't
//     overturn it) counts fully,
//   - a castle held but contested counts 60–90 % by lead,
//   - a castle not held but still winnable counts 20–40 % by own tiles
//     around it.
type Castellan struct{}

func (Castellan) Name() string { return "castellan" }

// castleFocus weighs castle points against other points.
const castleFocus = 2

func (Castellan) Choose(b *board.Board, c board.Chip, p int, rng *rand.Rand) hex.Hex {
	return bestBy(b, c, p, rng, func(b *board.Board) int {
		s := b.Score(p)
		v := 10 * (s.Total() - s.Castles) // in tenths of a point
		for _, h := range spaces(b, board.Castle) {
			v += castleFocus * board.CastlePoints * castleOutlook(b, h, p)
		}
		return v
	})
}

// castleOutlook rates player p's chance to hold castle c at game end, from
// 0 (none) to 10 (sure).
func castleOutlook(b *board.Board, c hex.Hex, p int) int {
	mine, other, free := castleTiles(b, c, p)
	owner, held := b.CastleOwner(c)
	lead := mine - other
	switch {
	case held && owner == p && free < lead:
		return 10
	case held && owner == p:
		return 6 + min(max(lead, 0), 3)
	case free > 0 && mine+free > other:
		return 2 + min(mine, 2)
	}
	return 0
}

// castleTiles counts the tiles of player p and of the strongest other player
// around castle c, and the free spaces around it that can still take a tile.
func castleTiles(b *board.Board, c hex.Hex, p int) (mine, other, free int) {
	others := map[int]int{}
	for _, n := range c.Neighbors() {
		t := b.Tiles[n]
		switch {
		case t == nil || !t.Kind.Buildable() || b.Blocked(n):
		case t.Piece == board.NoPiece:
			free++
		case t.Owner == p:
			mine++
		default:
			others[t.Owner]++
			other = max(other, others[t.Owner])
		}
	}
	return mine, other, free
}
