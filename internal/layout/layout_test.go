package layout

import (
	"math"
	"testing"

	"github.com/sboe0705/rebirth-go/internal/hex"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestRoundTrip(t *testing.T) {
	l := Layout{Size: 30, OriginX: 100, OriginY: 50}
	for q := -5; q <= 5; q++ {
		for r := -5; r <= 5; r++ {
			h := hex.Hex{Q: q, R: r}
			x, y := l.HexToPixel(h)
			if got := l.PixelToHex(x+3, y-4); got != h {
				t.Fatalf("%v -> %v", h, got)
			}
		}
	}
}

func TestView(t *testing.T) {
	l := Layout{Size: 10, OriginX: 500, OriginY: 400} // Hex{0,0} at the center
	v := l.View(2, 500, 400, 0, 0)
	if x, y := v.HexToPixel(hex.Hex{}); !near(x, 500) || !near(y, 400) {
		t.Fatalf("zoom moved the center to %v,%v, want 500,400", x, y)
	}
	x, y := l.HexToPixel(hex.Hex{Q: 1})
	vx, vy := v.HexToPixel(hex.Hex{Q: 1})
	if !near(vx, 500+2*(x-500)) || !near(vy, y) {
		t.Fatalf("zoomed point at %v,%v, want %v,%v", vx, vy, 500+2*(x-500), y)
	}
	if v.Size != 20 {
		t.Fatalf("zoomed size %v, want 20", v.Size)
	}
	p := l.View(1, 500, 400, 30, -20)
	if p.Size != l.Size || !near(p.OriginX, l.OriginX+30) || !near(p.OriginY, l.OriginY-20) {
		t.Fatalf("panned layout %+v, want size %v origin %v,%v", p, l.Size, l.OriginX+30, l.OriginY-20)
	}
}
