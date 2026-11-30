package board

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/sboe0705/rebirth-go/internal/hex"
)

func TestLoadExample(t *testing.T) {
	b, err := Load("example")
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Tiles) == 0 {
		t.Fatal("no tiles")
	}
}

func TestLoadFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mine.txt")
	if err := os.WriteFile(path, []byte("# comment\nOFS\n.EC\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if b.Name != "mine" || len(b.Tiles) != 5 {
		t.Fatalf("got name %q with %d tiles, want \"mine\" with 5", b.Name, len(b.Tiles))
	}
	if _, err := LoadFile(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Fatal("expected error for a missing file")
	}
	bad := filepath.Join(t.TempDir(), "bad.txt")
	if err := os.WriteFile(bad, []byte("OX"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(bad); err == nil {
		t.Fatal("expected error for an invalid map")
	}
}

func TestRadius(t *testing.T) {
	if n := len(Radius(4).Tiles); n != 61 {
		t.Fatalf("got %d tiles, want 61", n)
	}
}

func TestParseInvalid(t *testing.T) {
	if _, err := Parse("x", "OX"); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseKinds(t *testing.T) {
	b, err := Parse("x", "OFESCOKOR\nFsofe")
	if err != nil {
		t.Fatal(err)
	}
	want := []Kind{Empty, Food, Energy, Settlement, Castle, Empty, Cathedral, Empty, RoundTower}
	for col, k := range want {
		if got := b.Tiles[hex.FromOffset(col, 0)]; got.Kind != k || got.Bonus != NoBonus {
			t.Errorf("col %d: got %+v, want %v", col, got, k)
		}
	}
	for col, want := range []Tile{{Kind: Settlement, Bonus: Harbor}, {Kind: Empty, Bonus: WindCollector},
		{Kind: Food, Bonus: WindCollector}, {Kind: Energy, Bonus: WindCollector}} {
		if got := b.Tiles[hex.FromOffset(col+1, 1)]; got.Kind != want.Kind || got.Bonus != want.Bonus {
			t.Errorf("row 1 col %d: got %+v, want %+v", col+1, got, want)
		}
	}
	for _, m := range []string{"c", "k", "r"} {
		if _, err := Parse("x", m); err == nil {
			t.Errorf("expected error for %q", m)
		}
	}
}

func TestSettlementAreas(t *testing.T) {
	// One medium settlement and two separate small ones.
	b, err := Parse("x", "SS.S\n..F.S")
	if err != nil {
		t.Fatal(err)
	}
	sizes := map[int]int{}
	for _, a := range b.Settlements {
		sizes[a.Size()]++
	}
	if len(b.Settlements) != 3 || sizes[2] != 1 || sizes[1] != 2 {
		t.Fatalf("got %d settlements, sizes %v", len(b.Settlements), sizes)
	}
	if b.Tiles[hex.FromOffset(0, 0)].Area != b.Tiles[hex.FromOffset(1, 0)].Area {
		t.Fatal("adjacent settlement spaces not in the same settlement")
	}
	if _, err := Parse("x", "SSSSS"); err == nil {
		t.Fatal("expected error for settlement with 5 spaces")
	}
}

func TestParseRuleViolations(t *testing.T) {
	// two adjacent castles (row 0, col 1/2) and an inland wind collector
	b, err := Parse("t", "OCCO\nOOfOO\nOOOO")
	if err == nil {
		t.Fatal("expected error")
	}
	if b == nil || len(b.Tiles) != 13 {
		t.Fatalf("board not returned with the rule error: %v", b)
	}
	want := "t: castle at row 0, col 1 and castle at row 0, col 2 are adjacent\nwind collector at row 1, col 2 is not at the coast"
	if err.Error() != want {
		t.Fatalf("got %q, want %q", err, want)
	}
	if b, _ := Parse("t", "OX"); b != nil {
		t.Fatal("unknown character must not return a board")
	}
}

func TestValidate(t *testing.T) {
	for _, m := range []string{"CC", "KK", "RC", "KR", "OR\nC", "ss", "sS\n.s",
		"OOO\nOsO\nOOO", "OOO\nOfO\nOOO"} { // harbor / wind collector inland
		if _, err := Parse("t", m); err == nil {
			t.Errorf("%q: expected error", m)
		}
	}
	for _, m := range []string{"COK", "CK", "KC", "OK\nC", "sOs", "sS", "sSf", "OOO\nOSO\nOOO"} {
		if _, err := Parse("t", m); err != nil {
			t.Errorf("%q: %v", m, err)
		}
	}
}

func TestClone(t *testing.T) {
	b := placeAll(t, "OCOSS", 0, FoodFacility, 3, SettlementTile)
	c := b.Clone()
	if err := c.Place(hex.FromOffset(2, 0), EnergyFacility); err != nil {
		t.Fatal(err)
	}
	if err := c.Place(hex.FromOffset(4, 0), SettlementTile); err != nil {
		t.Fatal(err)
	}
	if b.Tiles[hex.FromOffset(2, 0)].Piece != NoPiece || b.Score(0) != (Score{Placed: 1, Castles: 5, OpenSettlements: 1}) {
		t.Fatalf("original changed: %+v", b.Score(0))
	}
	if got := c.Score(0); got != (Score{Placed: 1 + 1 + 8, Castles: 5}) {
		t.Fatalf("clone score %+v", got)
	}
}

func TestNames(t *testing.T) {
	text := "OCO\nKOS\n[2 players]\n.x.\n[names]\n# comment\n0 1 Wartburg\n1 0 Kloster Maulbronn\n"
	b, err := Parse("n", text)
	if err != nil {
		t.Fatal(err)
	}
	c, k := hex.FromOffset(1, 0), hex.FromOffset(0, 1)
	if got := b.SpaceName(c); got != "Wartburg" {
		t.Errorf("castle name %q", got)
	}
	if got := b.Title(k); got != "K1 Kloster Maulbronn" {
		t.Errorf("cathedral title %q", got)
	}
	if !b.Tiles[c].Locked {
		t.Error("lock grid before [names] ignored")
	}
	if got := b.Title(hex.FromOffset(2, 1)); got != "" {
		t.Errorf("settlement title %q, want none", got)
	}
	for _, bad := range []string{
		"OCO\n[names]\n0 0 Feld",                // not a castle or cathedral
		"OCO\n[names]\n0 1 A\n0 1 B",            // named twice
		"OCO\n[names]\n0 1",                     // no name
		"OCO\n[names]\nx 1 A",                   // no row
		"OCO\n[names]\n0 1 A\n[2 players]\n.x.", // locks after names
		"OCO\n[names]\n0 1 A\n[names]\n",        // section twice
	} {
		if _, err := Parse("bad", bad); err == nil {
			t.Errorf("no error for %q", bad)
		}
	}
}

func TestLoadGermany(t *testing.T) {
	b, err := Load("germany")
	if err != nil {
		t.Fatal(err)
	}
	named := 0
	for h, tl := range b.Tiles {
		if n := landNeighbors(b, h); n < 2 {
			t.Errorf("space %s has only %d neighbors", Pos(h), n)
		}
		if tl.Kind == Castle || tl.Kind == Cathedral {
			if b.SpaceName(h) == "" {
				t.Errorf("%v %s has no name", tl.Kind, b.Label(h))
			}
			// like on the Scotland map, no castle can be taken with fewer than 4 tiles
			n := 0
			for _, m := range h.Neighbors() {
				if x := b.Tiles[m]; x != nil && x.Kind.Buildable() {
					n++
				}
			}
			if tl.Kind == Castle && n < 4 {
				t.Errorf("castle %s has only %d buildable neighbors", b.Title(h), n)
			}
			named++
		}
	}
	if named != len(b.names) || named < 25 {
		t.Errorf("%d castles and cathedrals, %d names", named, len(b.names))
	}
}

// The Germany map has the space counts of the Scotland map, so it suits the
// players' tiles in the same way.
func TestGermanyCountsLikeScotland(t *testing.T) {
	counts := func(name string) map[string]int {
		b, err := Load(name)
		if err != nil {
			t.Fatal(err)
		}
		c := map[string]int{"spaces": len(b.Tiles)}
		for _, tl := range b.Tiles {
			c[tl.Kind.String()]++
			if tl.Bonus == Harbor {
				c["harbors"]++
			}
			if tl.Locked {
				c["locked"]++
			}
		}
		for _, a := range b.Settlements {
			c[fmt.Sprintf("settlements of %d", a.Size())]++
		}
		return c
	}
	if s, g := counts("scotland"), counts("germany"); !maps.Equal(s, g) {
		t.Errorf("germany %v, scotland %v", g, s)
	}
}
