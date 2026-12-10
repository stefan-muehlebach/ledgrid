package ledgrid

import (
	"image"
	"time"

	"github.com/stefan-muehlebach/gg/colors"
)

const (
	gameOfLifeRefreshRate = 125 * time.Millisecond
)

// ---------------------------------------------------------------------------

type GameOfLife struct {
	CanvasObjectEmbed
	Pos, Size          image.Point
	field              [][][]float64
	visField, actField int
	pal                ColorSource
	running            bool
	interval           time.Duration
	pit                time.Time
}

func NewGameOfLife(pos, size image.Point) *GameOfLife {
	g := &GameOfLife{Pos: pos, Size: size}
	g.CanvasObjectEmbed.Extend(g)
	g.field = make([][][]float64, 2)
	for i := range 2 {
		g.field[i] = make([][]float64, g.Size.X)
		for j := range g.field[i] {
			g.field[i][j] = make([]float64, g.Size.Y)
		}
	}
	g.visField = 0
	g.actField = 1
	g.interval = gameOfLifeRefreshRate
	pal := colors.NewColorStopsPalette("GameOfLife")
	pal.SetColorStop(0.0, colors.Black)
	pal.SetColorStop(0.9, colors.Blue)
	pal.SetColorStop(1.0, colors.White)
	g.pal = pal
	return g
}

func (g *GameOfLife) Set(col, row int) {
	g.field[g.visField][col][row] = 1.0
}

func (g *GameOfLife) Duration() time.Duration {
	return time.Duration(0)
}

func (g *GameOfLife) SetDuration(dur time.Duration) {}

func (g *GameOfLife) StartAt(t time.Time) {
	if g.running {
		return
	}
	// Would do starting things here.
	g.pit = t
	g.running = true
	AnimCtrl.Add(g)
}

func (g *GameOfLife) Start() {
	g.StartAt(AnimCtrl.Now())
}

func (g *GameOfLife) Stop() {
	if !g.running {
		return
	}
	// Would do the stopping things here.
	g.running = false
}

func (g *GameOfLife) Suspend() {}

func (g *GameOfLife) Continue() {}

func (g *GameOfLife) IsRunning() bool {
	return g.running
}

func (g *GameOfLife) numNeigbours(col, row int) (s int) {
	cols := []int{col - 1, col, col + 1}
	rows := []int{row - 1, row, row + 1}
	for _, c := range cols {
		if c < 0 || c >= g.Size.X {
			continue
		}
		for _, r := range rows {
			if c == col && r == row {
				continue
			}
			if r < 0 || r >= g.Size.Y {
				continue
			}
			if g.field[g.visField][c][r] == 1.0 {
				s += 1
			}
		}
	}
	return s
}

func (g *GameOfLife) Update(pit time.Time) bool {
	if time.Since(g.pit) < g.interval {
		return true
	}
	for col := range g.Size.X {
		for row := range g.Size.Y {
			n := g.numNeigbours(col, row)
			if g.field[g.visField][col][row] == 1.0 {
				switch {
				case n == 2, n == 3:
					g.field[g.actField][col][row] = 1.0
				default:
					g.field[g.actField][col][row] = 0.9
				}
			} else {
				if n == 3 {
					g.field[g.actField][col][row] = 1.0
				} else {
					g.field[g.actField][col][row] = 0.9 * g.field[g.visField][col][row]
				}
			}
		}
	}
	g.visField, g.actField = g.actField, g.visField
	g.pit = pit
	return true
}

func (g *GameOfLife) Draw(c *Canvas) {
	for col := range g.Size.X {
		for row := range g.Size.Y {
			c.Img.Set(col, row, g.pal.Color(g.field[g.visField][col][row]))
		}
	}
}
