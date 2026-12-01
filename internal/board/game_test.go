package board

import "testing"

// playOut places every tile on the first free space until the game is over.
func playOut(t *testing.T, g *Game) (moves int) {
	t.Helper()
	for !g.Over {
		p := g.Players[g.Turn]
		if !p.HasHand {
			t.Fatalf("player %d to move without a tile", g.Turn)
		}
		if err := g.Place(g.Board.FreeSpaces(p.Hand.Piece)[0]); err != nil {
			t.Fatal(err)
		}
		moves++
	}
	return moves
}

func TestGameTurns(t *testing.T) {
	b, err := Load("scotland")
	if err != nil {
		t.Fatal(err)
	}
	g := NewGame(b, 3, 1)
	if b.Players != 3 || g.Turn != 0 || b.DeckLen() == 0 {
		t.Fatalf("players %d, turn %d, deck %d", b.Players, g.Turn, b.DeckLen())
	}
	for want := range 3 {
		if g.Turn != want {
			t.Fatalf("turn %d, want %d", g.Turn, want)
		}
		if err := g.Place(b.FreeSpaces(g.Players[g.Turn].Hand.Piece)[0]); err != nil {
			t.Fatal(err)
		}
	}
	if g.Turn != 0 {
		t.Fatalf("turn %d after a round, want 0", g.Turn)
	}
}

func TestGameUsesAllTiles(t *testing.T) {
	// The small example map fills up, so tiles get discarded.
	b, err := Load("example")
	if err != nil {
		t.Fatal(err)
	}
	g := NewGame(b, 2, 3)
	moves := playOut(t, g)
	if want := 2 * (len(ChipSetFor(2)) - SetAside); moves+len(g.Discards) != want {
		t.Errorf("%d placed + %d discarded, want %d tiles", moves, len(g.Discards), want)
	}
	for _, p := range g.Players {
		if p.HasHand || p.Supply.Len() > 0 {
			t.Error("tiles left after the game")
		}
	}
	if w := g.Winners(); len(w) == 0 {
		t.Error("no winner")
	}
}

func TestWinnersShareTies(t *testing.T) {
	b, err := Parse("t", "OOOO")
	if err != nil {
		t.Fatal(err)
	}
	g := NewGame(b, 3, 1)
	if w := g.Winners(); len(w) != 3 {
		t.Errorf("Winners = %v, want all 3 (0 points each)", w)
	}
}
