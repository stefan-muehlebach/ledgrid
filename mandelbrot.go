package ledgrid

import (
	"image"
	"image/draw"
    "log"
	"time"

	"github.com/stefan-muehlebach/gg/colors"
	"github.com/stefan-muehlebach/mandel"
	"github.com/stefan-muehlebach/mandel/f64"
)

const (
	mandelbrotRefreshRate = 200 * time.Millisecond
    mandelbrotPath = "GrosseTour"
    mandelbrotPalette = "Neon"
)

// ---------------------------------------------------------------------------

type Mandelbrot struct {
	NormAnimationEmbed
	CanvasObjectEmbed
	Pos, Size image.Point
	field     mandel.Field
	path      mandel.Path
	pal       colors.Palette
	running   bool
}

func NewMandelbrot(pos, size image.Point) *Mandelbrot {
    var err error
    var ok bool

	m := &Mandelbrot{Pos: pos, Size: size}
	m.NormAnimationEmbed.Extend(m)
	m.CanvasObjectEmbed.Extend(m)
	m.field = f64.NewField(size.X, size.Y, mandel.Samp4x4)
    m.path = f64.NewPath()
    if err = m.path.Read(mandelbrotPath); err != nil {
        log.Fatalf("No path found")
    }
	m.pal, ok = mandel.PalMap[mandelbrotPalette]
    if !ok {
        log.Fatalf("No palette found")
    }
	m.field.SetPalette(m.pal)
    m.field.SetPaletteLen(-1)
	return m
}

func (m *Mandelbrot) Init() {
}
func (m *Mandelbrot) Tick(t float64) {
    view := m.path.GetView(t)
    m.field.CalcMandelbrot(view)
    // m.field.AdjPalette()
}

func (m *Mandelbrot) Draw(c *Canvas) {
    // log.Printf("field : %+v\n", m.field)
    // log.Printf("canvas: %+v\n", c)
	draw.Draw(c.Img, m.field.Bounds(), m.field, image.Point{}, draw.Src)
}
