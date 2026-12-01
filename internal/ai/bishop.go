package ai

import (
	"math/rand/v2"
	"slices"

	"github.com/sboe0705/rebirth-go/internal/board"
	"github.com/sboe0705/rebirth-go/internal/hex"
)

// Bishop goes for cathedrals and mission cards. Like Greedy it rates the
// score after the placement, but instead of the points of the fulfilled
// mission cards held right now it counts
//   - every cathedral with an own cathedral on it as a card worth
//     bishopCard points, as long as the deck has cards,
//   - held mission cards twice: fulfilled ones fully, the others by how
//     close the player is to the leader (up to half).
type Bishop struct{}

func (Bishop) Name() string { return "bishop" }

const (
	missionFocus = 2 // weighs mission points against other points
	bishopCard   = 4 // expected points of a mission card not drawn yet
)

func (Bishop) Choose(b *board.Board, c board.Chip, p int, rng *rand.Rand) hex.Hex {
	cards := b.DeckLen() > 0 // the trial boards hide the deck
	return bestBy(b, c, p, rng, func(b *board.Board) int {
		s := b.Score(p)
		v := 10 * (s.Total() - s.Missions) // in tenths of a point
		if cards {
			for _, h := range spaces(b, board.Cathedral) {
				if slices.Contains(b.CathedralStack(h), p) {
					v += 10 * bishopCard
				}
			}
		}
		for _, m := range b.Missions(p) {
			v += missionFocus * missionOutlook(b, m, p)
		}
		return v
	})
}

// missionOutlook rates player p's mission card m in tenths of a point: the
// full points if it is fulfilled now, else up to half of them by p's count
// compared to the leader's.
func missionOutlook(b *board.Board, m board.Mission, p int) int {
	if b.Fulfilled(m, p) {
		return 10 * m.Points()
	}
	mine, best := b.MissionCount(m, p), 0
	for q := range max(b.Players, 1) {
		best = max(best, b.MissionCount(m, q))
	}
	if mine == 0 || best == 0 {
		return 0
	}
	return 10 * m.Points() * mine / (2 * best)
}
