package render

import (
	"bytes"
	"image/color"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/sboe0705/rebirth-go/internal/board"
	"github.com/sboe0705/rebirth-go/internal/hex"
	"github.com/sboe0705/rebirth-go/internal/layout"
)

var (
	regular = mustFont(goregular.TTF)
	bold    = mustFont(gobold.TTF)

	panelBg   = color.RGBA{0x0c, 0x18, 0x26, 0xd0} // premultiplied alpha
	panelEdge = color.RGBA{0x5a, 0x6a, 0x7a, 0xff}
	textCol   = color.RGBA{0xff, 0xff, 0xff, 0xff}
	dimCol    = color.RGBA{0xc8, 0xd2, 0xdc, 0xff}
	doneCol   = color.RGBA{0x8c, 0xe0, 0x7a, 0xff} // fulfilled mission card
	hoverBg   = color.RGBA{0x30, 0x40, 0x52, 0xff}
	labelCol  = color.RGBA{0x20, 0x20, 0x20, 0xff} // castle / cathedral labels
	nameBg    = color.RGBA{0xf0, 0xf0, 0xf0, 0xd0} // band behind castle / cathedral names
)

// minLabelFont is the smallest font size in pixels for space labels.
const minLabelFont = 8

func mustFont(ttf []byte) *text.GoTextFaceSource {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(ttf))
	if err != nil {
		panic(err)
	}
	return s
}

// Panel is what a player's corner panel shows.
type Panel struct {
	Player int
	Name   string
	Active bool // player to move
	Points int
	Label  string      // next to the points, e.g. "points"
	Detail []string    // small lines under the points
	Hand   *board.Chip // tile in hand, nil if not shown
}

// LogEntry is one move in the move log.
type LogEntry struct {
	Player int
	Chip   board.Chip
	Head   string   // e.g. "You +9"
	Lines  []string // reasons, wrapped to the log width
}

// MissionLine is one of the user's mission cards in the missions box.
type MissionLine struct {
	Name      string
	Points    int // points when fulfilled
	Fulfilled bool
}

// DrawMissions draws the user's mission cards into the missions box of u;
// line hover (-1 for none) is highlighted.
func DrawMissions(dst *ebiten.Image, u layout.HUD, lines []MissionLine, hover int) {
	r, f := u.Missions, u.Font
	if r.H < 3*f {
		return
	}
	vector.FillRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), panelBg, true)
	vector.StrokeRect(dst, float32(r.X), float32(r.Y), float32(r.W), float32(r.H), 1, panelEdge, true)
	pad := 0.7 * f
	total := 0
	for _, m := range lines {
		if m.Fulfilled {
			total += m.Points
		}
	}
	drawText(dst, "Your missions", bold, f, r.X+pad, r.Y+pad, textCol)
	if len(lines) > 0 {
		t := "+" + strconv.Itoa(total)
		drawText(dst, t, bold, f, r.X+r.W-pad-text.Advance(t, &text.GoTextFace{Source: bold, Size: f}), r.Y+pad, textCol)
	} else {
		for i, s := range wrap("Place a tile next to a cathedral to draw a card.", regular, 0.9*f, r.W-2*pad) {
			drawText(dst, s, regular, 0.9*f, r.X+pad, u.MissionRow(i).Y, dimCol)
		}
	}
	for i, m := range lines {
		row := u.MissionRow(i)
		if row.Y+row.H > r.Y+r.H {
			break
		}
		if i == hover {
			vector.FillRect(dst, float32(row.X+1), float32(row.Y), float32(row.W-2), float32(row.H), hoverBg, true)
		}
		pts, c := "0", dimCol
		if m.Fulfilled {
			pts, c = "+"+strconv.Itoa(m.Points), doneCol
		}
		ty := row.Y + 0.1*f
		drawText(dst, pts, bold, 0.9*f, r.X+pad, ty, c)
		// shrink long names to the box width
		nx, w := r.X+pad+2.2*f, r.W-2*pad-2.2*f
		size := 0.9 * f
		if a := text.Advance(m.Name, &text.GoTextFace{Source: regular, Size: size}); a > w {
			size *= w / a
		}
		drawText(dst, m.Name, regular, size, nx, ty+(0.9*f-size)/2, c)
	}
}

// DrawLabels writes the labels of castle and cathedral spaces ("C7", "K3")
// at the top of the space and their names, if the map has them, at the
// bottom, if the spaces are large enough to read them.
func DrawLabels(dst *ebiten.Image, b *board.Board, l layout.Layout) {
	size := 0.3 * l.Size
	if size < minLabelFont {
		return
	}
	face := &text.GoTextFace{Source: bold, Size: size}
	// names first: a name's band can reach into the label of the space below
	for _, names := range []bool{true, false} {
		for h := range b.Tiles {
			s := b.Label(h)
			if s == "" || b.Blocked(h) {
				continue
			}
			x, y := l.HexToPixel(h)
			if names {
				drawName(dst, b.SpaceName(h), x, y, l.Size)
			} else {
				drawText(dst, s, bold, size, x-text.Advance(s, face)/2, y-0.9*l.Size, labelCol)
			}
		}
	}
}

// drawName writes name in up to two lines on a light band in the lower part
// of the space with center x, y and radius r, shrunk to the space's width.
func drawName(dst *ebiten.Image, name string, x, y, r float64) {
	if name == "" {
		return
	}
	lines := []string{name}
	if i := strings.LastIndex(name, " "); i > 0 {
		lines = []string{name[:i], name[i+1:]}
	}
	size, w := 0.24*r, 0.0
	for _, s := range lines {
		w = max(w, text.Advance(s, &text.GoTextFace{Source: regular, Size: size}))
	}
	if w > 1.6*r {
		size, w = size*1.6*r/w, 1.6*r
	}
	if size < minLabelFont {
		return
	}
	face := &text.GoTextFace{Source: regular, Size: size}
	h := float64(len(lines)) * 1.1 * size
	ty := y + 0.82*r - h
	vector.FillRect(dst, float32(x-w/2-0.08*r), float32(ty), float32(w+0.16*r), float32(h), nameBg, true)
	for _, s := range lines {
		drawText(dst, s, regular, size, x-text.Advance(s, face)/2, ty, labelCol)
		ty += 1.1 * size
	}
}

// DrawPanel draws player panel p into r with font size f.
func DrawPanel(dst *ebiten.Image, r layout.Rect, f float64, p Panel) {
	x, y, w, h := float32(r.X), float32(r.Y), float32(r.W), float32(r.H)
	vector.FillRect(dst, x, y, w, h, panelBg, true)
	if p.Active {
		vector.StrokeRect(dst, x, y, w, h, float32(0.25*f), PlayerColors[p.Player], true)
	} else {
		vector.StrokeRect(dst, x, y, w, h, 1, panelEdge, true)
	}
	pad := 0.7 * f
	tx := r.X + pad
	if p.Active {
		drawTriangle(dst, tx, r.Y+pad+0.65*f, 0.4*f, PlayerColors[p.Player])
		tx += 1.0 * f
	}
	drawSwatch(dst, tx+0.5*f, r.Y+pad+0.65*f, 0.55*f, p.Player)
	drawText(dst, p.Name, bold, f, tx+1.3*f, r.Y+pad, textCol)

	py := r.Y + pad + 1.6*f
	pts := strconv.Itoa(p.Points)
	drawText(dst, pts, bold, 2*f, r.X+pad, py, textCol)
	pw := text.Advance(pts, &text.GoTextFace{Source: bold, Size: 2 * f})
	drawText(dst, p.Label, regular, f, r.X+pad+pw+0.4*f, py+0.8*f, dimCol)

	ly := py + 2.5*f
	for _, d := range p.Detail {
		drawText(dst, d, regular, 0.9*f, r.X+pad, ly, dimCol)
		ly += 1.25 * f
	}
	if p.Hand != nil {
		// the tile in hand at the top right, as on the board
		hr := 1.7 * f
		l := layout.Layout{Size: hr / pieceScale, OriginX: r.X + r.W - pad - hr, OriginY: r.Y + pad + hr}
		drawPiece(dst, l, hex.Hex{}, *p.Hand, p.Player)
	}
}

// DrawLog draws the move log (newest first) into r; entries that don't fit
// are left out, older ones are paler.
func DrawLog(dst *ebiten.Image, r layout.Rect, f float64, entries []LogEntry) {
	lh := 1.3 * f
	y := r.Y
	if len(entries) == 0 || r.H < 2*lh {
		return
	}
	drawText(dst, "Last moves", bold, f, r.X, y, dimCol)
	y += 1.6 * f
	for i, e := range entries {
		lines := []string{}
		for _, s := range e.Lines {
			lines = append(lines, wrap(s, regular, 0.9*f, r.W-1.6*f)...)
		}
		if y+lh*float64(1+len(lines)) > r.Y+r.H {
			return
		}
		a := 1 - 0.07*float32(i)
		l := layout.Layout{Size: 0.55 * f / pieceScale, OriginX: r.X + 0.55*f, OriginY: y + 0.65*f}
		drawPiece(dst, l, hex.Hex{}, e.Chip, e.Player)
		drawText(dst, e.Head, bold, f, r.X+1.6*f, y, fade(textCol, a))
		y += lh
		for _, s := range lines {
			drawText(dst, s, regular, 0.9*f, r.X+1.6*f, y, fade(dimCol, a))
			y += 1.1 * f
		}
		y += 0.35 * f
	}
}

// TextColor returns the standard text colour.
func TextColor() color.Color { return textCol }

// DrawTextCentered draws s in bold font size f, horizontally centered at
// cx with its top at y.
func DrawTextCentered(dst *ebiten.Image, s string, f, cx, y float64, c color.Color) {
	face := &text.GoTextFace{Source: bold, Size: f}
	drawText(dst, s, bold, f, cx-text.Advance(s, face)/2, y, c)
}

// DrawButton draws a button with label inside r; selected buttons are
// highlighted with the accent colour.
func DrawButton(dst *ebiten.Image, r layout.Rect, f float64, label string, selected bool) {
	x, y, w, h := float32(r.X), float32(r.Y), float32(r.W), float32(r.H)
	bg := panelBg
	edge := panelEdge
	fg := textCol
	if selected {
		bg = color.RGBA{0x1d, 0x4e, 0xd8, 0xd0} // player 0 blue, premultiplied
		edge = PlayerColors[0]
	}
	vector.FillRect(dst, x, y, w, h, bg, true)
	vector.StrokeRect(dst, x, y, w, h, 2, edge, true)
	face := &text.GoTextFace{Source: bold, Size: f}
	adv := text.Advance(label, face)
	drawText(dst, label, bold, f, r.X+(r.W-adv)/2, r.Y+(r.H-f)/2-0.1*f, fg)
}

// DrawBanner draws s on a dark background, horizontally centered at cx
// with its middle at cy, wrapped to at most maxW wide; alpha 0..1 fades it.
func DrawBanner(dst *ebiten.Image, s string, f, cx, cy, maxW float64, alpha float32) {
	pad, lh := 0.8*f, 1.3*f
	lines := wrap(s, bold, f, maxW-2*pad)
	face := &text.GoTextFace{Source: bold, Size: f}
	w := 0.0
	for _, l := range lines {
		w = max(w, text.Advance(l, face))
	}
	h := lh * float64(len(lines))
	top := cy - h/2
	vector.FillRect(dst, float32(cx-w/2-pad), float32(top-pad), float32(w+2*pad), float32(h+2*pad), fade(panelBg, alpha), true)
	for i, l := range lines {
		drawText(dst, l, bold, f, cx-text.Advance(l, face)/2, top+float64(i)*lh, fade(textCol, alpha))
	}
}

func drawText(dst *ebiten.Image, s string, src *text.GoTextFaceSource, size, x, y float64, c color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, &text.GoTextFace{Source: src, Size: size}, op)
}

// wrap splits s into lines no wider than width in font src at size f.
func wrap(s string, src *text.GoTextFaceSource, f, width float64) []string {
	face := &text.GoTextFace{Source: src, Size: f}
	var out []string
	line := ""
	for _, w := range strings.Fields(s) {
		try := w
		if line != "" {
			try = line + " " + w
		}
		if line != "" && text.Advance(try, face) > width {
			out, line = append(out, line), w
			continue
		}
		line = try
	}
	if line != "" {
		out = append(out, line)
	}
	return out
}

// drawSwatch draws a small hexagon in the colour of player p.
func drawSwatch(dst *ebiten.Image, x, y, r float64, p int) {
	drawHex(dst, layout.Layout{Size: r, OriginX: x, OriginY: y}, hex.Hex{}, 1, PlayerColors[p], borderCol)
}

// drawTriangle draws a right-pointing triangle centered at (x, y).
func drawTriangle(dst *ebiten.Image, x, y, r float64, c color.Color) {
	var p vector.Path
	p.MoveTo(float32(x-r*0.7), float32(y-r))
	p.LineTo(float32(x+r), float32(y))
	p.LineTo(float32(x-r*0.7), float32(y+r))
	p.Close()
	fill(dst, &p, c)
}

// fade scales a premultiplied colour by alpha.
func fade(c color.RGBA, a float32) color.RGBA {
	return color.RGBA{uint8(float32(c.R) * a), uint8(float32(c.G) * a), uint8(float32(c.B) * a), uint8(float32(c.A) * a)}
}
