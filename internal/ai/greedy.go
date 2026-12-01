package ai

import (
	"math/rand/v2"

	"github.com/sboe0705/rebirth-go/internal/board"
	"github.com/sboe0705/rebirth-go/internal/hex"
)

// Greedy places the chip where it raises the player's score (as if the game
// ended now) the most; ties are broken at random. It looks only at this
// placement, not at later moves. The score counts the player's own mission
// cards; a card drawn by the trial placement is not known (board.Clone hides
// the deck), so it adds nothing.
type Greedy struct{}

func (Greedy) Name() string { return "greedy" }

func (Greedy) Choose(b *board.Board, c board.Chip, p int, rng *rand.Rand) hex.Hex {
	return bestBy(b, c, p, rng, func(b *board.Board) int { return b.Score(p).Total() })
}

// bestBy tries chip c of player p on every allowed space and returns the one
// whose board value rates highest; ties are broken at random. value rates
// p's position on a board (in any unit, higher is better); it must be an
// integer so the ratings don't depend on map order.
func bestBy(b *board.Board, c board.Chip, p int, rng *rand.Rand, value func(*board.Board) int) hex.Hex {
	var top []hex.Hex
	most := 0
	for _, h := range b.FreeSpaces(c.Piece) {
		t := b.Clone()
		if err := t.PlaceChip(h, c, p); err != nil {
			continue // FreeSpaces only lists allowed spaces
		}
		switch v := value(t); {
		case len(top) == 0 || v > most:
			top, most = []hex.Hex{h}, v
		case v == most:
			top = append(top, h)
		}
	}
	return top[rng.IntN(len(top))]
}

// spaces returns the spaces of kind k that are in play (not locked).
func spaces(b *board.Board, k board.Kind) []hex.Hex {
	var out []hex.Hex
	for h, t := range b.Tiles {
		if t.Kind == k && !b.Blocked(h) {
			out = append(out, h)
		}
	}
	return out
}
