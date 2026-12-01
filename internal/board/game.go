package board

import (
	"math/rand/v2"

	"github.com/sboe0705/rebirth-go/internal/hex"
)

// Game runs the turns of one game on a board: every player draws tiles from
// an own shuffled supply and places them in turn order. Who decides where a
// tile goes (the user or a computer strategy) is up to the caller.
type Game struct {
	Board    *Board
	Players  []*Player
	Turn     int        // index of the player to move
	Over     bool       // all supplies empty, game ended
	Rand     *rand.Rand // for the computer players' choices
	Discards []Discard  // tiles that fit nowhere, oldest first
}

// Player is a player's supply and the tile in hand.
type Player struct {
	Supply  *Supply
	Hand    Chip
	HasHand bool
}

// Discard is a tile that fit nowhere and was put aside (the rules don't
// cover this case).
type Discard struct {
	Player int
	Chip   Chip
	Drawn  bool // just drawn; false if it was the tile in hand
}

// NewGame sets up n players on b, each with an own shuffled supply, deals
// the mission cards and gives the first turn to player 0. The seed fixes the
// tile order, the mission cards and Rand.
func NewGame(b *Board, n int, seed uint64) *Game {
	b.Players = n
	g := &Game{Board: b, Rand: rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15))}
	for i := range n {
		g.Players = append(g.Players, &Player{Supply: NewSupplyFor(seed+uint64(i)*0x632be59bd9b4e019, n)})
	}
	b.SetDeck(NewDeck(b, seed^0x5851f42d4c957f2d))
	g.Turn = n - 1
	g.nextTurn()
	return g
}

// Place puts the current player's tile at h, draws a new one and passes the
// turn on.
func (g *Game) Place(h hex.Hex) error {
	p := g.Players[g.Turn]
	if err := g.Board.PlaceChip(h, p.Hand, g.Turn); err != nil {
		return err
	}
	p.HasHand = false
	g.refill(g.Turn)
	g.nextTurn()
	return nil
}

// Winners returns the players with the most points. The tie-break by
// castles is not modelled, so ties are shared.
func (g *Game) Winners() []int {
	best, out := -1, []int(nil)
	for i := range g.Players {
		switch t := g.Board.Score(i).Total(); {
		case t > best:
			best, out = t, []int{i}
		case t == best:
			out = append(out, i)
		}
	}
	return out
}

// refill makes sure player i holds a tile that fits on the board. Tiles that
// fit nowhere are discarded.
func (g *Game) refill(i int) {
	p := g.Players[i]
	if p.HasHand && g.Board.CanPlaceAnywhere(p.Hand.Piece) {
		return
	}
	if p.HasHand {
		g.Discards = append(g.Discards, Discard{i, p.Hand, false})
	}
	for {
		c, ok := p.Supply.Draw()
		if !ok {
			p.HasHand, p.Hand = false, Chip{}
			return
		}
		if g.Board.CanPlaceAnywhere(c.Piece) {
			p.Hand, p.HasHand = c, true
			return
		}
		g.Discards = append(g.Discards, Discard{i, c, true})
	}
}

// nextTurn passes the turn clockwise to the next player who still has a
// tile; the game is over when nobody has one.
func (g *Game) nextTurn() {
	n := len(g.Players)
	for i := 1; i <= n; i++ {
		t := (g.Turn + i) % n
		if g.refill(t); g.Players[t].HasHand {
			g.Turn = t
			return
		}
	}
	g.Over = true
}
