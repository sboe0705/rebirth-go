package ai

import (
	"slices"
	"strings"
	"testing"

	"github.com/sboe0705/rebirth-go/internal/board"
)

func TestParseStrategies(t *testing.T) {
	s, err := ParseStrategies("random, greedy,greedy")
	if err != nil || len(s) != 3 || s[0].Name() != "random" || s[2].Name() != "greedy" {
		t.Fatalf("ParseStrategies = %v, %v", s, err)
	}
	if _, err := ParseStrategies("random,genius"); err == nil {
		t.Error("unknown strategy: no error")
	}
}

func TestSimulate(t *testing.T) {
	newBoard := func(uint64) (*board.Board, error) { return board.Load("scotland") }
	st := []Strategy{Random{}, Greedy{}}
	r, err := Simulate(newBoard, st, 6, 1)
	if err != nil {
		t.Fatal(err)
	}
	games := 0
	for i := range st {
		games += r.Wins[i]
	}
	if games+r.Ties[0] != 6 || r.Ties[0] != r.Ties[1] {
		t.Errorf("wins %v, ties %v in 6 games", r.Wins, r.Ties)
	}
	if r.Points[1] <= r.Points[0] {
		t.Errorf("greedy %d points, random %d", r.Points[1], r.Points[0])
	}
	again, _ := Simulate(newBoard, st, 6, 1)
	if !slices.Equal(again.Points, r.Points) {
		t.Errorf("same seed: points %v, then %v", r.Points, again.Points)
	}
	var out strings.Builder
	if err := r.Report(&out); err != nil || !strings.Contains(out.String(), "greedy") {
		t.Errorf("Report = %q, %v", out.String(), err)
	}
}
