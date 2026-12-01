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
	before := b.Score(p).Total()
	var top []hex.Hex
	most := 0
	for _, h := range b.FreeSpaces(c.Piece) {
		t := b.Clone()
		if err := t.PlaceChip(h, c, p); err != nil {
			continue // FreeSpaces only lists allowed spaces
		}
		switch gain := t.Score(p).Total() - before; {
		case len(top) == 0 || gain > most:
			top, most = []hex.Hex{h}, gain
		case gain == most:
			top = append(top, h)
		}
	}
	return top[rng.IntN(len(top))]
}
