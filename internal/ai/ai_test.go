package ai

import (
	"math/rand/v2"
	"testing"

	"github.com/sboe0705/rebirth-go/internal/board"
	"github.com/sboe0705/rebirth-go/internal/hex"
)

func parse(t *testing.T, text string) *board.Board {
	t.Helper()
	b, err := board.Parse("t", text)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestGreedyTakesMostPoints(t *testing.T) {
	// A food facility next to the two placed ones scores 3; col 4 or 5 score 1.
	b := parse(t, "OOOEOO")
	for _, col := range []int{0, 1} {
		if err := b.Place(hex.FromOffset(col, 0), board.FoodFacility); err != nil {
			t.Fatal(err)
		}
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for range 20 {
		if h := (Greedy{}).Choose(b, board.Chip{Piece: board.FoodFacility}, 0, rng); h != hex.FromOffset(2, 0) {
			t.Fatalf("Choose = %v, want col 2", h)
		}
	}
}

func TestGreedyCountsCastles(t *testing.T) {
	// Next to the castle the facility scores 1 + 5 castle points.
	b := parse(t, "OOOOC")
	rng := rand.New(rand.NewPCG(1, 2))
	if h := (Greedy{}).Choose(b, board.Chip{Piece: board.EnergyFacility}, 0, rng); h != hex.FromOffset(3, 0) {
		t.Fatalf("Choose = %v, want col 3", h)
	}
}

func TestGreedyCountsMissions(t *testing.T) {
	// Player 0 holds "Most cathedrals" and has 1 cathedral, player 1 has 2.
	// A food facility scores 1 at col 4 and col 8, but col 4 reaches cathedral
	// K2 and ties for most cathedrals (+5).
	b := parse(t, "OKO.OKO.O")
	b.Players = 2
	b.SetDeck([]board.Mission{{Kind: board.MostCathedrals}, {Kind: board.CathedralBonus}, {Kind: board.CathedralBonus}})
	for _, m := range []struct{ col, p int }{{0, 0}, {2, 1}, {6, 1}} {
		if err := b.PlaceChip(hex.FromOffset(m.col, 0), board.Chip{Piece: board.FoodFacility}, m.p); err != nil {
			t.Fatal(err)
		}
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for range 20 {
		if h := (Greedy{}).Choose(b, board.Chip{Piece: board.FoodFacility}, 0, rng); h != hex.FromOffset(4, 0) {
			t.Fatalf("Choose = %v, want col 4", h)
		}
	}
}

func TestRandomUsesAllSpaces(t *testing.T) {
	b := parse(t, "OOOO")
	rng := rand.New(rand.NewPCG(1, 2))
	seen := map[hex.Hex]bool{}
	for range 100 {
		seen[Random{}.Choose(b, board.Chip{Piece: board.FoodFacility}, 0, rng)] = true
	}
	if len(seen) != 4 {
		t.Errorf("chose %d of 4 spaces", len(seen))
	}
}

func TestLevelStrategy(t *testing.T) {
	want := map[Level]string{Easy: "random", Normal: "greedy", Hard: "castellan"}
	for _, l := range Levels {
		if got := l.Strategy().Name(); got != want[l] {
			t.Errorf("%v.Strategy() = %s, want %s", l, got, want[l])
		}
	}
}

func TestParseLevel(t *testing.T) {
	for _, l := range Levels {
		if got, err := ParseLevel(l.String()); err != nil || got != l {
			t.Errorf("ParseLevel(%q) = %v, %v", l, got, err)
		}
	}
	if _, err := ParseLevel("insane"); err == nil {
		t.Error("ParseLevel(insane): no error")
	}
}

func TestCastellanSecuresCastle(t *testing.T) {
	// Player 0 holds castle C (col 5) with col 4; col 6 is free, so the castle
	// is contested. Col 2 scores 3, col 6 only 1 but makes the castle safe.
	b := parse(t, "OOO.OCO")
	for _, col := range []int{0, 1, 4} {
		if err := b.Place(hex.FromOffset(col, 0), board.FoodFacility); err != nil {
			t.Fatal(err)
		}
	}
	rng := rand.New(rand.NewPCG(1, 2))
	c := board.Chip{Piece: board.FoodFacility}
	if h := (Greedy{}).Choose(b, c, 0, rng); h != hex.FromOffset(2, 0) {
		t.Fatalf("Greedy = %v, want col 2", h)
	}
	if h := (Castellan{}).Choose(b, c, 0, rng); h != hex.FromOffset(6, 0) {
		t.Fatalf("Castellan = %v, want col 6", h)
	}
}

func TestBishopVisitsCathedral(t *testing.T) {
	// Col 2 scores 3; col 4 or 6 score 1 but put a cathedral on K and draw a card.
	b := parse(t, "OOO.OKO")
	b.SetDeck([]board.Mission{{Kind: board.CathedralBonus}})
	for _, col := range []int{0, 1} {
		if err := b.Place(hex.FromOffset(col, 0), board.FoodFacility); err != nil {
			t.Fatal(err)
		}
	}
	rng := rand.New(rand.NewPCG(1, 2))
	c := board.Chip{Piece: board.FoodFacility}
	if h := (Greedy{}).Choose(b, c, 0, rng); h != hex.FromOffset(2, 0) {
		t.Fatalf("Greedy = %v, want col 2", h)
	}
	for range 20 {
		if h := (Bishop{}).Choose(b, c, 0, rng); h != hex.FromOffset(4, 0) && h != hex.FromOffset(6, 0) {
			t.Fatalf("Bishop = %v, want col 4 or 6", h)
		}
	}
	b.SetDeck(nil) // no cards left: the cathedral is worth nothing
	if h := (Bishop{}).Choose(b, c, 0, rng); h != hex.FromOffset(2, 0) {
		t.Fatalf("Bishop without cards = %v, want col 2", h)
	}
}
