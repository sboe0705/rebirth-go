package ai

import (
	"fmt"
	"io"
	"math/rand/v2"
	"strings"
	"text/tabwriter"

	"github.com/sboe0705/rebirth-go/internal/board"
)

// Strategies lists all strategies by name.
var Strategies = []Strategy{Random{}, Greedy{}, Castellan{}, Bishop{}}

// ParseStrategies returns the strategies named in a comma-separated list,
// e.g. "random,greedy,greedy".
func ParseStrategies(s string) ([]Strategy, error) {
	var out []Strategy
	var names []string
	for _, st := range Strategies {
		names = append(names, st.Name())
	}
next:
	for _, name := range strings.Split(s, ",") {
		name = strings.TrimSpace(name)
		for _, st := range Strategies {
			if st.Name() == name {
				out = append(out, st)
				continue next
			}
		}
		return nil, fmt.Errorf("unknown strategy %q (%s)", name, strings.Join(names, ", "))
	}
	return out, nil
}

// Result sums up a series of simulated games, per entry of the strategy list.
type Result struct {
	Strategies []Strategy
	Games      int
	Wins       []int // games won alone
	Ties       []int // games won together with others
	Points     []int // final points over all games
}

// Simulate plays games games between the strategies, one player each. Game i
// is played on newBoard(s) with seed s derived from seed, so a seed
// reproduces the series. The seats rotate from game to game, so every
// strategy moves first equally often.
func Simulate(newBoard func(seed uint64) (*board.Board, error), strategies []Strategy, games int, seed uint64) (Result, error) {
	n := len(strategies)
	r := Result{Strategies: strategies, Games: games, Wins: make([]int, n), Ties: make([]int, n), Points: make([]int, n)}
	seeds := rand.New(rand.NewPCG(seed, 0xda942042e4dd58b5))
	for i := range games {
		s := seeds.Uint64()
		b, err := newBoard(s)
		if err != nil {
			return r, fmt.Errorf("game %d: %w", i+1, err)
		}
		g := board.NewGame(b, n, s)
		entry := func(seat int) int { return (seat + i) % n }
		for !g.Over {
			c := g.Players[g.Turn].Hand
			if err := g.Place(strategies[entry(g.Turn)].Choose(b, c, g.Turn, g.Rand)); err != nil {
				return r, fmt.Errorf("game %d: %s: %w", i+1, strategies[entry(g.Turn)].Name(), err)
			}
		}
		for seat := range n {
			r.Points[entry(seat)] += b.Score(seat).Total()
		}
		w := g.Winners()
		for _, seat := range w {
			if len(w) == 1 {
				r.Wins[entry(seat)]++
			} else {
				r.Ties[entry(seat)]++
			}
		}
	}
	return r, nil
}

// Report writes a table with the wins, shared wins and average points per
// strategy.
func (r Result) Report(w io.Writer) error {
	t := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(t, "player\tstrategy\twins\tshared\tavg points\t")
	for i, st := range r.Strategies {
		avg := 0.0
		if r.Games > 0 {
			avg = float64(r.Points[i]) / float64(r.Games)
		}
		fmt.Fprintf(t, "%d\t%s\t%d (%.0f%%)\t%d\t%.1f\t\n", i+1, st.Name(), r.Wins[i], percent(r.Wins[i], r.Games), r.Ties[i], avg)
	}
	return t.Flush()
}

func percent(n, of int) float64 {
	if of == 0 {
		return 0
	}
	return 100 * float64(n) / float64(of)
}
