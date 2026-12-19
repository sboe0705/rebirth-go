package main

import (
	"flag"
	"fmt"
	"log"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/sboe0705/rebirth-go/internal/ai"
	"github.com/sboe0705/rebirth-go/internal/board"
	"github.com/sboe0705/rebirth-go/internal/hex"
	"github.com/sboe0705/rebirth-go/internal/layout"
	"github.com/sboe0705/rebirth-go/internal/render"
)

const (
	screenW, screenH = 1024, 768 // initial window size
	maxPlayers       = 4
	computerDelay    = 40  // ticks (1/60 s) before a computer player places its tile
	msgTicks         = 240 // how long a message is shown (the last second fading)
	logLen           = 8   // moves shown in the log
	panSlop          = 12  // pixels a finger may move before a touch becomes a pan
	minZoom, maxZoom = 1.0, 5.0
	minButtonH       = 44 // minimum button height in pixels for touch screens
)

// player is the user (index 0) or a computer player.
type player struct {
	name     string
	computer bool
}

// move is a placement for the move log.
type move struct {
	player int
	chip   board.Chip
	gains  []board.Gain
}

// touchState tracks one active finger. Ebitengine's JS backend calls
// preventDefault on touchstart, which suppresses the browser's compatibility
// mouse events, so touch input is handled through the touch API directly.
type touchState struct {
	x, y, px, py   float64 // current and previous position
	startX, startY float64 // position when the touch started
	moved          bool    // dragging: a pan/zoom gesture, not a tap
	inPlay         bool    // started during gameplay; a tap may place a tile
}

type game struct {
	board      *board.Board
	layout     layout.Layout // fitted to the available area
	view       layout.Layout // layout after the user's zoom and pan
	hud        layout.HUD
	w, h       int // current screen size; the layout is refitted when it changes
	seed       uint64
	level      ai.Level    // computer players' strength, chosen on the start screen
	play       *board.Game // turns, supplies and hands; nil until the number of players is chosen
	players    []*player   // names, same order as play.Players
	seen       int         // discards in play.Discards already announced
	wait       int         // ticks until the computer player to move places
	hover      hex.Hex
	hoverValid bool   // whether the hover preview should be drawn
	moves      []move // newest first, at most logLen
	msg        string
	msgT       int // ticks the message is still shown

	touches  map[ebiten.TouchID]*touchState
	touchIDs []ebiten.TouchID // buffer for AppendTouchIDs
	// Pinch state of the previous tick; pinchDist 0 means no pinch active.
	pinchDist, pinchX, pinchY float64
	zoom                      float64    // user zoom factor; 1 shows the fitted board
	panX, panY                float64    // pan offset in pixels
	boardCenter               [2]float64 // board center in pixels at the fitted layout

	cathedrals   bool        // the map has cathedral spaces, so mission cards are in play
	hoverMission int         // index of the user's mission card under the cursor, -1 for none
	fitBox       layout.Rect // missions box the board layout was fitted around
}

// say shows message s for a few seconds.
func (g *game) say(s string) { g.msg, g.msgT = s, msgTicks }

// startButton is a clickable button on the start screen.
type startButton struct {
	rect     layout.Rect
	label    string
	selected bool
	action   func()
}

// startButtons returns the difficulty and player-count buttons for the start
// screen, laid out in two rows centered on the screen.
func (g *game) startButtons() []startButton {
	f := g.hud.Font
	gap := 0.6 * f
	// shrink buttons to fit the narrowest row (player count) on the screen
	bw := math.Min(5.5*f, (float64(g.w)-2*gap-float64(maxPlayers-1)*gap)/float64(maxPlayers))
	bh := math.Max(2.6*f, minButtonH)
	cx, cy := float64(g.w)/2, float64(g.h)/2

	var buttons []startButton
	// difficulty row
	levels := ai.Levels
	rowW := float64(len(levels))*bw + float64(len(levels)-1)*gap
	y := cy - 0.2*f
	for i, l := range levels {
		x := cx - rowW/2 + float64(i)*(bw+gap)
		buttons = append(buttons, startButton{
			rect:     layout.Rect{X: x, Y: y, W: bw, H: bh},
			label:    l.String(),
			selected: l == g.level,
			action:   func() { g.level = l },
		})
	}
	// player count row
	y += bh + 3*f
	rowW = float64(maxPlayers)*bw + float64(maxPlayers-1)*gap
	for n := 1; n <= maxPlayers; n++ {
		x := cx - rowW/2 + float64(n-1)*(bw+gap)
		buttons = append(buttons, startButton{
			rect:   layout.Rect{X: x, Y: y, W: bw, H: bh},
			label:  fmt.Sprintf("%d", n),
			action: func() { g.start(n) },
		})
	}
	return buttons
}

// start sets up n players: the user and n-1 computer players; the user
// moves first.
func (g *game) start(n int) {
	for i := range n {
		p := &player{name: "You"}
		if i > 0 {
			p.name, p.computer = fmt.Sprintf("Computer %d", i), true
		}
		g.players = append(g.players, p)
	}
	g.play = board.NewGame(g.board, n, g.seed)
	g.afterTurn()
}

// afterTurn announces discarded tiles and starts the next computer player's pause.
func (g *game) afterTurn() {
	for _, d := range g.play.Discards[g.seen:] {
		if d.Drawn {
			g.say(fmt.Sprintf("%s: drawn %v fits nowhere, discarded", g.players[d.Player].name, d.Chip))
		} else {
			g.say(fmt.Sprintf("%s: %v fits nowhere, discarded", g.players[d.Player].name, d.Chip))
		}
	}
	g.seen = len(g.play.Discards)
	g.wait = computerDelay
}

// place puts the current player's tile at h, draws a new one and ends the turn.
func (g *game) place(h hex.Hex) error {
	turn, hand := g.play.Turn, g.play.Players[g.play.Turn].Hand
	cards := len(g.board.Missions(0))
	if err := g.play.Place(h); err != nil {
		return err
	}
	if ms := g.board.Missions(0); len(ms) > cards {
		g.say("New mission card: " + g.board.MissionName(ms[len(ms)-1]))
	}
	g.moves = append([]move{{turn, hand, g.board.LastGains()}}, g.moves...)
	g.moves = g.moves[:min(len(g.moves), logLen)]
	g.afterTurn()
	return nil
}

// clickStartButton activates the start screen button at (x, y), if any.
func (g *game) clickStartButton(x, y float64) {
	for _, b := range g.startButtons() {
		if x >= b.rect.X && x < b.rect.X+b.rect.W && y >= b.rect.Y && y < b.rect.Y+b.rect.H {
			b.action()
			return
		}
	}
}

// updateTouches tracks the active fingers: a tap places a tile on release, a
// drag pans the board, and two fingers pinch to zoom and pan.
func (g *game) updateTouches() {
	ids := ebiten.AppendTouchIDs(g.touchIDs[:0])
	g.touchIDs = ids
	seen := make(map[ebiten.TouchID]bool, len(ids))
	for _, id := range ids {
		x, y := ebiten.TouchPosition(id)
		t, ok := g.touches[id]
		if !ok {
			t = &touchState{
				x: float64(x), y: float64(y), px: float64(x), py: float64(y),
				startX: float64(x), startY: float64(y), inPlay: g.players != nil,
			}
			g.touches[id] = t
			if !t.inPlay {
				g.clickStartButton(t.x, t.y) // a tap on the start screen
			}
		} else {
			t.px, t.py = t.x, t.y
			t.x, t.y = float64(x), float64(y)
		}
		seen[id] = true
	}
	for id, t := range g.touches {
		if seen[id] {
			continue
		}
		if t.inPlay && !t.moved && g.players != nil && !g.play.Over && !g.players[g.play.Turn].computer {
			h := g.view.PixelToHex(t.x, t.y)
			if g.board.Tiles[h] != nil {
				if err := g.place(h); err != nil {
					g.say(fmt.Sprintf("Cannot place %v: %v", g.play.Players[g.play.Turn].Hand, err))
				}
			}
		}
		delete(g.touches, id)
	}

	switch len(g.touches) {
	case 1:
		g.pinchDist = 0
		for _, t := range g.touches {
			if !t.moved && math.Hypot(t.x-t.startX, t.y-t.startY) > panSlop {
				t.moved = true
			}
			if t.moved {
				g.panX += t.x - t.px
				g.panY += t.y - t.py
			}
		}
	case 2:
		var ts [2]*touchState
		for i, t := range g.touches {
			ts[i] = t
		}
		d := math.Hypot(ts[0].x-ts[1].x, ts[0].y-ts[1].y)
		mx, my := (ts[0].x+ts[1].x)/2, (ts[0].y+ts[1].y)/2
		if g.pinchDist > 0 {
			g.zoom = min(max(g.zoom*d/g.pinchDist, minZoom), maxZoom)
			g.panX += mx - g.pinchX
			g.panY += my - g.pinchY
		}
		g.pinchDist, g.pinchX, g.pinchY = d, mx, my
		for _, t := range g.touches {
			t.moved = true // a pinch never places a tile
		}
	default:
		g.pinchDist = 0
		for _, t := range g.touches {
			t.moved = true
		}
	}
	g.applyView()
}

// applyView applies the user's zoom and pan to the fitted layout. The pan is
// clamped so the board center stays on the screen.
func (g *game) applyView() {
	k := g.zoom
	cx, cy := float64(g.w)/2, float64(g.h)/2
	tx := k*g.boardCenter[0] + (1-k)*cx
	ty := k*g.boardCenter[1] + (1-k)*cy
	g.panX = min(max(g.panX, -tx), float64(g.w)-tx)
	g.panY = min(max(g.panY, -ty), float64(g.h)-ty)
	g.view = g.layout.View(k, cx, cy, g.panX, g.panY)
}

func (g *game) Update() error {
	g.updateTouches()

	if g.players == nil {
		for l, k := range map[ai.Level]ebiten.Key{ai.Easy: ebiten.KeyE, ai.Normal: ebiten.KeyN, ai.Hard: ebiten.KeyH} {
			if inpututil.IsKeyJustPressed(k) {
				g.level = l
			}
		}
		for n := 1; n <= maxPlayers; n++ {
			if inpututil.IsKeyJustPressed(ebiten.Key1 + ebiten.Key(n-1)) {
				g.start(n)
			}
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			x, y := ebiten.CursorPosition()
			g.clickStartButton(float64(x), float64(y))
		}
		return nil
	}
	if g.msgT > 0 {
		g.msgT--
	}
	g.hoverValid = true
	switch len(g.touches) {
	case 0:
		x, y := ebiten.CursorPosition()
		g.hover = g.view.PixelToHex(float64(x), float64(y))
	case 1:
		// The hover preview follows a finger that is not panning.
		for _, t := range g.touches {
			if t.moved {
				g.hoverValid = false
			} else {
				g.hover = g.view.PixelToHex(t.x, t.y)
			}
		}
	default:
		g.hoverValid = false // pinching
	}
	x, y := ebiten.CursorPosition()
	g.hoverMission = -1
	hud := g.hudNow()
	for i := range g.board.Missions(0) {
		if r := hud.MissionRow(i); g.cathedrals && float64(x) >= r.X && float64(x) < r.X+r.W && float64(y) >= r.Y && float64(y) < r.Y+r.H {
			g.hoverMission = i
		}
	}
	if g.play.Over {
		return nil
	}
	if g.players[g.play.Turn].computer {
		if g.wait--; g.wait <= 0 {
			if err := g.place(g.level.Strategy().Choose(g.board, g.play.Players[g.play.Turn].Hand, g.play.Turn, g.play.Rand)); err != nil {
				return err // refill guarantees a free space
			}
		}
		return nil
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && g.board.Tiles[g.hover] != nil {
		if err := g.place(g.hover); err != nil {
			g.say(fmt.Sprintf("Cannot place %v: %v", g.play.Players[g.play.Turn].Hand, err))
		}
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(render.Background)
	render.DrawBoard(screen, g.board, g.view)
	render.DrawLabels(screen, g.board, g.view)
	f := g.hud.Font
	if g.players == nil {
		cx := float64(g.w) / 2
		cy := float64(g.h) / 2
		render.DrawBanner(screen, "rebirth-go", 1.6*f, cx, cy-5*f, float64(g.w)-2*g.hud.Gap, 1)
		buttons := g.startButtons()
		diffY := buttons[0].rect.Y - 1.5*f
		playersY := buttons[len(ai.Levels)].rect.Y - 1.5*f
		render.DrawTextCentered(screen, "Difficulty", f, cx, diffY, render.TextColor())
		render.DrawTextCentered(screen, "Players (you + computers)", f, cx, playersY, render.TextColor())
		for _, b := range buttons {
			render.DrawButton(screen, b.rect, f, b.label, b.selected)
		}
		return
	}
	hand := g.play.Players[g.play.Turn].Hand
	if g.hoverValid && !g.play.Over && !g.players[g.play.Turn].computer && g.board.Tiles[g.hover] != nil {
		render.DrawHover(screen, g.view, g.hover, hand.Piece, g.board.CanPlace(g.hover, hand.Piece) == nil)
	}
	for i := range g.players {
		render.DrawPanel(screen, g.hud.Panels[i], f, g.panel(i))
	}
	hud := g.hudNow()
	render.DrawLog(screen, g.hud.Log, f, g.logEntries())
	if g.cathedrals {
		var lines []render.MissionLine
		for _, m := range g.board.Missions(0) {
			lines = append(lines, render.MissionLine{Name: g.board.MissionName(m), Points: m.Points(), Fulfilled: g.board.Fulfilled(m, 0)})
		}
		render.DrawMissions(screen, hud, lines, g.hoverMission)
		if ms := g.board.Missions(0); g.hoverMission >= 0 && (ms[g.hoverMission].Kind == board.CastleTiles || ms[g.hoverMission].Kind == board.CathedralTiles) {
			render.DrawHighlight(screen, g.view, ms[g.hoverMission].Target)
		}
	}
	// messages at the bottom, centered between the two bottom panels; on
	// narrow screens the panels leave no room, so show them above them.
	l, r := g.hud.Panels[0], g.hud.Panels[3]
	cx, cy, mw := (l.X+l.W+r.X)/2, l.Y+l.H-2*f, r.X-l.X-l.W-2*g.hud.Gap
	if g.hud.Narrow {
		cx, cy, mw = float64(g.w)/2, l.Y-g.hud.Gap-f, float64(g.w)-2*g.hud.Gap
	}
	switch {
	case g.play.Over:
		render.DrawBanner(screen, strings.TrimSpace("Game over. "+g.winner()), 1.2*f, cx, cy, mw, 1)
	case g.msgT > 0:
		render.DrawBanner(screen, g.msg, f, cx, cy, mw, min(1, float32(g.msgT)/60))
	}
}

// hudNow returns the HUD with the missions box sized for the user's cards
// (no box on maps without cathedrals or before the game starts).
func (g *game) hudNow() layout.HUD {
	if !g.cathedrals || g.players == nil {
		return g.hud
	}
	return g.hud.WithMissions(len(g.board.Missions(0)))
}

// panel collects what the corner panel of player i shows. A computer
// player's mission cards are secret: their points are left out until the
// game is over.
func (g *game) panel(i int) render.Panel {
	q, qp, sc := g.players[i], g.play.Players[i], g.board.Score(i)
	over := g.play.Over
	pn := render.Panel{
		Player: i, Name: q.name, Active: !over && i == g.play.Turn,
		Points: sc.Total(), Label: "points",
		Detail: []string{
			fmt.Sprintf("placed %d · castles %d · open %d", sc.Placed, sc.Castles, sc.OpenSettlements),
			fmt.Sprintf("%d tiles in supply", qp.Supply.Len()),
		},
	}
	if cards := len(g.board.Missions(i)); g.cathedrals {
		switch {
		case over:
			pn.Detail[1] = fmt.Sprintf("missions +%d (%d cards)", sc.Missions, cards)
		case q.computer:
			pn.Points -= sc.Missions
			pn.Detail[1] = fmt.Sprintf("%d tiles · %d missions", qp.Supply.Len(), cards)
		}
	}
	if q.computer {
		pn.Detail[1] += " · " + g.level.String()
	}
	if over {
		pn.Label = "final score"
	}
	if qp.HasHand && !over && (!q.computer || pn.Active) {
		h := qp.Hand
		pn.Hand = &h
	}
	return pn
}

// logEntries describes the recent moves, e.g. head "You +9" with lines
// "+1 harbor", "+8 medium settlement completed", "Computer 1: castle lost".
func (g *game) logEntries() []render.LogEntry {
	var out []render.LogEntry
	for _, m := range g.moves {
		own, lines, others := 0, []string{}, []int{}
		for _, x := range m.gains {
			if x.Player == m.player {
				own += x.Points
				lines = append(lines, reason(x))
			} else if !slices.Contains(others, x.Player) {
				others = append(others, x.Player)
			}
		}
		for _, q := range others {
			var rs []string
			for _, x := range m.gains {
				if x.Player == q {
					rs = append(rs, reason(x))
				}
			}
			lines = append(lines, g.players[q].name+": "+strings.Join(rs, ", "))
		}
		out = append(out, render.LogEntry{
			Player: m.player, Chip: m.chip, Lines: lines,
			Head: fmt.Sprintf("%s %+d", g.players[m.player].name, own),
		})
	}
	return out
}

// reason formats one gain, e.g. "+8 medium settlement completed".
func reason(x board.Gain) string {
	if x.Points == 0 {
		return x.Reason
	}
	return fmt.Sprintf("%+d %s", x.Points, x.Reason)
}

// winner names the player(s) with the most points (ties are shared).
func (g *game) winner() string {
	w := g.play.Winners()
	if len(g.players) == 1 {
		return ""
	}
	var names []string
	for _, i := range w {
		names = append(names, g.players[i].name)
	}
	if len(names) > 1 {
		return "Tie: " + strings.Join(names, ", ")
	}
	if w[0] == 0 {
		return "You win!"
	}
	return names[0] + " wins."
}

// Layout uses the full window (resizable / maximizable) and refits the
// board when the window size or the missions box changes.
func (g *game) Layout(w, h int) (int, int) {
	if w != g.w || h != g.h {
		g.w, g.h = w, h
		g.hud = layout.NewHUD(float64(w), float64(h))
		g.fitBox = layout.Rect{X: -1} // force a refit
	}
	if box := g.hudNow().Missions; box != g.fitBox {
		g.fitBox = box
		avoid := g.hud.Panels[:]
		if box.H > 0 {
			avoid = append(avoid, box)
		}
		hexes := slices.Collect(maps.Keys(g.board.Tiles))
		g.layout = layout.Fit(hexes, g.hud.Board, avoid)
		minX, minY := math.Inf(1), math.Inf(1)
		maxX, maxY := math.Inf(-1), math.Inf(-1)
		for _, h := range hexes {
			for _, c := range g.layout.Corners(h) {
				minX, maxX = math.Min(minX, c[0]), math.Max(maxX, c[0])
				minY, maxY = math.Min(minY, c[1]), math.Max(maxY, c[1])
			}
		}
		g.boardCenter = [2]float64{(minX + maxX) / 2, (minY + maxY) / 2}
	}
	g.applyView()
	return w, h
}

func main() {
	mapName := flag.String("map", "random", `"random", name of an embedded map (internal/board/maps/<name>.txt) or path to a map file (contains "/" or ends in ".txt")`)
	seed := flag.Uint64("seed", 0, "seed for the random map, the tile order and the computer moves (0 = new random seed)")
	players := flag.Int("players", 0, fmt.Sprintf("number of players 1-%d: you + computer players (0 = choose at start)", maxPlayers))
	level := flag.String("level", "normal", "computer players: easy (random), normal (most points now) or hard (most points, aims for castles)")
	lax := flag.Bool("lax", false, "also load maps that break the map rules; the problems are printed as warnings")
	simulate := flag.String("simulate", "", `play games without window between computer strategies, one player each, e.g. "random,greedy,greedy"; prints the wins`)
	games := flag.Int("games", 100, "number of games for -simulate")
	flag.Parse()
	if runtime.GOOS == "js" {
		*mapName = "random" // the browser version only plays random maps
	}

	if *players < 0 || *players > maxPlayers {
		log.Fatalf("-players must be between 0 and %d", maxPlayers)
	}
	lvl, err := ai.ParseLevel(*level)
	if err != nil {
		log.Fatal(err)
	}
	if *seed == 0 {
		*seed = rand.Uint64()
	}
	load := func(seed uint64) (*board.Board, error) {
		if *mapName == "random" {
			return board.Random(seed, board.DefaultRandom)
		}
		if strings.ContainsRune(*mapName, filepath.Separator) || strings.Contains(*mapName, "/") || strings.HasSuffix(*mapName, ".txt") {
			return board.LoadFile(*mapName)
		}
		return board.Load(*mapName)
	}
	b, err := load(*seed)
	if err != nil {
		if b == nil || !*lax {
			log.Fatal(err)
		}
		log.Printf("warning: the map breaks the map rules:\n%v", err)
	}
	if *simulate != "" {
		where := "map " + b.Name
		if *mapName == "random" {
			where = "a new random map each game"
		}
		runSimulation(*simulate, *games, *seed, where, func(s uint64) (*board.Board, error) {
			b, err := load(s)
			if err != nil && b != nil && *lax {
				err = nil // already warned above
			}
			return b, err
		})
		return
	}
	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	title := "rebirth-go – " + b.Name
	if *mapName != "random" {
		title += fmt.Sprintf(" (seed %d)", *seed)
	}
	ebiten.SetWindowTitle(title)
	g := &game{board: b, seed: *seed, level: lvl, hoverMission: -1, zoom: 1, touches: map[ebiten.TouchID]*touchState{}}
	for _, t := range b.Tiles {
		g.cathedrals = g.cathedrals || t.Kind == board.Cathedral
	}
	if *players > 0 {
		g.start(*players)
	}
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}

// runSimulation plays games games between the comma-separated strategies
// without window and prints the wins per strategy.
func runSimulation(list string, games int, seed uint64, where string, newBoard func(uint64) (*board.Board, error)) {
	strategies, err := ai.ParseStrategies(list)
	if err != nil {
		log.Fatal(err)
	}
	if len(strategies) > maxPlayers {
		log.Fatalf("-simulate: at most %d strategies (one per player)", maxPlayers)
	}
	if games < 1 {
		log.Fatal("-games must be at least 1")
	}
	fmt.Printf("%d games, %d players, %s, seed %d (seats rotate every game)\n\n", games, len(strategies), where, seed)
	r, err := ai.Simulate(newBoard, strategies, games, seed)
	if err != nil {
		log.Fatal(err)
	}
	if err := r.Report(os.Stdout); err != nil {
		log.Fatal(err)
	}
}
