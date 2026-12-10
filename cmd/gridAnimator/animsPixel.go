package main

import (
	"bufio"
	"context"
	"image"
	"log"
	"math"
	rand "math/rand/v2"
	"os"
	"time"

	"github.com/stefan-muehlebach/gg/colors"
	"github.com/stefan-muehlebach/gg/geom"
	"github.com/stefan-muehlebach/ledgrid"
	"golang.org/x/image/math/fixed"
)

func init() {
	// programList.AddTitle("Pixel Animations")
	programList.Add("Game of Life", "Pixel", GameOfLife)
    programList.Add("Mandelbrot", "Pixel", Mandelbrot)
	programList.Add("Moving pixels", "Pixel", MovingPixels)
	programList.Add("Pixel im Stau", "Pixel", CrowdedPixels)
	programList.Add("Wort fuer Wort Anzeige vor gluehenden Pixeln",
		"Pixel", GlowingWords)
	programList.Add("Waves of colors", "Pixel", ColorWaves)
	programList.Add("Fireplace", "Pixel", Fireplace)
	programList.Add("Shader using palettes", "Pixel", PaletteShader)
	programList.Add("Shader using colors", "Pixel", ColorShader)
}

var (
	message = "Stefan und Benedict haben sich entschieden"
)

// Hilfsfunktioenchen (sogar generisch!)
func abs[T ~int | ~float64](i T) T {
	if i < 0 {
		return -i
	} else {
		return i
	}
}

//----------------------------------------------------------------------------

func CrowdedPixels(ctx context.Context, c *ledgrid.Canvas) {
	mainSeq := ledgrid.NewSequence()
	grp := ledgrid.NewGroup()

	posList := make([]geom.Point, 0)
	for y := 0; y < height; y++ {
		for x := 0; x < width/2; x++ {
			posList = append(posList, geom.Point{float64(x), float64(y)})
		}
	}
	permList := rand.Perm(len(posList))

	minPt := geom.Point{0, 0}
	maxPt := geom.Point{float64(width / 2), float64(height)}
	//sz := maxPt.Sub(minPt)
	t := maxPt.Distance(minPt)
	dp := geom.Point{float64(width) / 2.0, 0.0}
	for i, pos := range posList {
		pixSeq := ledgrid.NewSequence()
		t1 := pos.Distance(minPt) / t
		t2 := pos.Distance(maxPt) / t
		dest := posList[permList[i]].Add(dp)
		dot := ledgrid.NewDot(pos, colors.RGBA{
			uint8(255 * t1 * t2),
			uint8(255 * (1.0 - t1)),
			uint8(255 * (1.0 - t2)),
			0xFF})
		c.Add(dot)
		posAnim1 := ledgrid.NewPositionAnim(dot, dest, time.Second+rand.N(time.Second))
		posAnim2 := ledgrid.NewPositionAnim(dot, pos, time.Second+rand.N(time.Second))
		pixSeq.Add(posAnim1, ledgrid.NewDelay(1*time.Second), posAnim2)
		grp.Add(pixSeq)
	}
	mainSeq.Add(ledgrid.NewDelay(time.Second), grp)
	mainSeq.RepeatCount = ledgrid.AnimationRepeatForever
	mainSeq.Start()
}

//----------------------------------------------------------------------------

func MovingPixels(ctx context.Context, c *ledgrid.Canvas) {
	mainSeq := ledgrid.NewSequence()
	grp := ledgrid.NewGroup()

	xMin, xMax := float64(0), float64(width/2-1)
	yMin, yMax := float64(0), float64(height-1)

	// Je zwei gegenueberliegende Seiten des Rechtecks werden in einer Schleife
	// erstellt. Als erstes die horizontalen, d.h. obere und untere Seite.
	colorList := [][]colors.RGBA{
		{colors.RandColorByGroup(colors.Blues).Dark(0.1),
			colors.RandColorByGroup(colors.Greens).Dark(0.1)},
		{colors.RandColorByGroup(colors.Reds).Dark(0.1),
			colors.RandColorByGroup(colors.Pinks).Dark(0.1)},
	}
	edgeList := [][]geom.Point{
		{geom.Point{0.0, yMin},
			geom.Point{0.0, yMax}},
		{geom.Point{xMin, 0.0},
			geom.Point{xMax, 0.0}},
	}

	newPos := func(id, side int, v float64) geom.Point {
		pos := edgeList[id][side]
		if id == 0 {
			pos.X = v
		} else {
			pos.Y = v
		}
		return pos
	}

	dp := geom.Point{20, 0}

	posList := make([]geom.Point, 0)

	// Zuerst werden die horizontalen, d.h. die obere und untere Seite
	// erstellt.
	for j := range 2 {
		posList = posList[:0]
		for x := xMin + 1; x <= xMax-1; x++ {
			posList = append(posList, newPos(0, j, float64(x)))
		}
		posPerm := rand.Perm(len(posList))

		for i, pos := range posList {
			pixSeq := ledgrid.NewSequence()
			dest := newPos(0, (j+1)%2, posList[posPerm[i]].X).Add(dp)
			pix := ledgrid.NewDot(pos, colorList[0][j])
			c.Add(pix)
			posAnim1 := ledgrid.NewPositionAnim(pix, dest, time.Second+rand.N(time.Second))
			posAnim2 := ledgrid.NewPositionAnim(pix, pos, time.Second+rand.N(time.Second))
			pixSeq.Add(posAnim1, ledgrid.NewDelay(2*time.Second), posAnim2)
			grp.Add(pixSeq)
		}
	}

	// Anschliessend werden die vertikalen, d.h. linke und rechte Seite
	// erstellt.
	for j := range 2 {
		posList = posList[:0]
		for y := yMin + 1; y <= yMax-1; y++ {
			posList = append(posList, newPos(1, j, float64(y)))
		}
		posPerm := rand.Perm(len(posList))

		for i, pos := range posList {
			pixSeq := ledgrid.NewSequence()
			dest := posList[posPerm[i]].Add(dp)
			pix := ledgrid.NewDot(pos, colorList[1][j])
			c.Add(pix)
			posAnim1 := ledgrid.NewPositionAnim(pix, dest, time.Second+rand.N(time.Second))
			posAnim2 := ledgrid.NewPositionAnim(pix, pos, time.Second+rand.N(time.Second))
			pixSeq.Add(posAnim1, ledgrid.NewDelay(2*time.Second), posAnim2)
			grp.Add(pixSeq)
		}
	}

	mainSeq.Add(grp, ledgrid.NewDelay(time.Second))
	mainSeq.RepeatCount = ledgrid.AnimationRepeatForever
	mainSeq.Start()
}

//----------------------------------------------------------------------------

var (
	colorList = [][]colors.RGBA{
		{colors.RGBA{0xb9, 0xb9, 0x0a, 0xff},
			colors.RGBA{0x0a, 0x58, 0x53, 0xff}}, // Yellow to LightBlue
		{colors.RGBA{0xa6, 0x0c, 0x5f, 0xff},
			colors.RGBA{0x00, 0x00, 0x80, 0xff}}, // DeepPink to DarkBlue
		{colors.RGBA{0x95, 0x95, 0x00, 0xff},
			colors.RGBA{0x71, 0x0e, 0x00, 0xff}}, // Yellow to OrangeRed
		{colors.RGBA{0x00, 0x74, 0x00, 0xff},
			colors.RGBA{0x9a, 0x22, 0x22, 0xff}}, // DarkGreen to DarkRed
		{colors.RGBA{0x81, 0x41, 0x24, 0xff},
			colors.RGBA{0x4c, 0x8b, 0xaa, 0xff}}, // Salmon to LightBlue
	}
)

func GlowingWords(ctx context.Context, c *ledgrid.Canvas) {
	aGrpLedColor := ledgrid.NewGroup()
	//dur := 3 * time.Second
	//numReps := 3

	f, err := os.Open(wordFile)
	if err != nil {
		log.Fatal(err)
	}
	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanWords)

	pal1 := ledgrid.PaletteMap["YellowBlueBack"]
	pal2 := ledgrid.PaletteMap["PinkBlueBack"]
	pal3 := ledgrid.PaletteMap["YellowOrangeBack"]

	pulseDur := 2 * time.Second
	palFader := ledgrid.NewPaletteFader(pal1)
	palAnim2 := ledgrid.NewPaletteFadeAnim(palFader, pal2, 6*time.Second)
	palAnim3 := ledgrid.NewPaletteFadeAnim(palFader, pal3, 5*time.Second)
	palAnim1 := ledgrid.NewPaletteFadeAnim(palFader, pal1, 4*time.Second)

	for y := range c.Rect.Dy() {
		for x := range c.Rect.Dx() {
			pt := image.Point{x, y}
			pix := ledgrid.NewPixel(pt, colorList[0][0])

			c.Add(pix)

			aPal := ledgrid.NewPaletteAnim(pix, palFader, pulseDur)
			aPal.AutoReverse = true
			aPal.RepeatCount = ledgrid.AnimationRepeatForever
			aPal.Pos = rand.Float64()

			palFader := ledgrid.NewTimeline(36 * time.Second)
			palFader.RepeatCount = ledgrid.AnimationRepeatForever
			palFader.Add(8*time.Second, ledgrid.NewTask(func() {
				palAnim2.Start()
			}))
			palFader.Add(21*time.Second, ledgrid.NewTask(func() {
				palAnim3.Start()
			}))
			palFader.Add(32*time.Second, ledgrid.NewTask(func() {
				palAnim1.Start()
			}))

			aGrpPixColor := ledgrid.NewGroup()
			aGrpPixColor.Add(aPal, palFader)

			aGrpLedColor.Add(aGrpPixColor)

			//aColorCyc := ledgrid.NewColorAnim(pix, colorList[0][1], dur)
			//aColorCyc.AutoReverse = true
			//aColorCyc.RepeatCount = numReps
			//aColorCyc.Curve = ledgrid.AnimationLinear
			// aColorCyc.Pos = tx/2.0
			//aColorCyc.Pos = rand.Float64() / 2.0

			//aColorSeq := ledgrid.NewSequence(aColorCyc)

			//for _, colPair := range colorList[1:] {

			//	aColorTrans := ledgrid.NewColorAnim(pix, colPair[0], dur)
			//	aColorTrans.Curve = ledgrid.AnimationLinear

			//	aColorCyc := ledgrid.NewColorAnim(pix, colPair[1], dur)
			//	aColorCyc.AutoReverse = true
			//	aColorCyc.RepeatCount = numReps
			//	aColorCyc.Curve = ledgrid.AnimationLinear

			//	aColorSeq.Add(aColorTrans, aColorCyc)
			//}

			//aColorTrans := ledgrid.NewColorAnim(pix, colorList[0][0], dur)
			//aColorTrans.Curve = ledgrid.AnimationLinear

			//aColorSeq.Add(aColorTrans)
			//aColorSeq.RepeatCount = ledgrid.AnimationRepeatForever

			//aGrpLedColor.Add(aColorSeq)
		}
	}

	txt := ledgrid.NewFixedText(fixed.P(width/2, height/2), "", colors.White.Alpha(0))
	txt.SetAlign(ledgrid.AlignCenter | ledgrid.AlignMiddle)

	txtFadeIn := ledgrid.NewFadeAnim(txt, ledgrid.FadeIn, 500*time.Millisecond)
	txtColorOut := ledgrid.NewColorAnim(txt, colors.Black, 1000*time.Millisecond)
	txtFadeOut := ledgrid.NewFadeAnim(txt, ledgrid.FadeOut, 2000*time.Millisecond)

	txtNextWord := ledgrid.NewTask(func() {
		if scanner.Scan() {
			txt.SetText(scanner.Text())
		}
		txt.Color = colors.White.Alpha(0)
	})
	txtSeq := ledgrid.NewSequence(txtNextWord, txtFadeIn,
		ledgrid.NewDelay(time.Second), txtColorOut, txtFadeOut)
	txtSeq.RepeatCount = ledgrid.AnimationRepeatForever

	c.Add(txt)
	txtSeq.Start()
	aGrpLedColor.Start()
}

//----------------------------------------------------------------------------

const (
	randPalName  = "Randomizer"
	randPalSize  = 100
	randDarkness = 0.1
)

func ColorWaves(ctx context.Context, c *ledgrid.Canvas) {
	aGrpLedColor := ledgrid.NewGroup()
	dur := randPalSize * time.Second
	pal := colors.NewLinearPalette(randPalName)
	var col, oldCol colors.RGBA
	for i := 0; i < randPalSize; i++ {
		col = colors.RandColor().Dark(0.5)
		for i > 0 && col.Dist(oldCol) < 128/2 {
			col = colors.RandColor().Dark(0.5)
		}
		pal.AddColor(col)
		oldCol = col
	}

	mp := c.Rect.Min.Add(c.Rect.Max).Div(2)

	for y := range c.Rect.Dy() {
		for x := range c.Rect.Dx() {
			pt := image.Point{x, y}
			v := pt.Sub(mp)
			dist := math.Hypot(float64(v.X), float64(v.Y))

			pix := ledgrid.NewPixel(pt, colorList[0][0])

			c.Add(pix)

			aColorPal := ledgrid.NewPaletteAnim(pix, pal, dur)
			aColorPal.AutoReverse = true
			aColorPal.RepeatCount = ledgrid.AnimationRepeatForever
			aColorPal.Curve = ledgrid.AnimationLinear
			// aColorPal.Pos = (25.0-dist)/25.0/128.0
			aColorPal.Pos = ((25.0-dist)/25.0 + rand.Float64()) / 128.0
			aGrpLedColor.Add(aColorPal)
		}
	}
	aGrpLedColor.Start()
}

//----------------------------------------------------------------------------

func Fireplace(ctx context.Context, c *ledgrid.Canvas) {
	fire := ledgrid.NewFire(image.Point{}, image.Point{width, height})
	c.Add(fire)
	fire.Start()
}

//----------------------------------------------------------------------------

func GameOfLife(ctx context.Context, c *ledgrid.Canvas) {
	game := ledgrid.NewGameOfLife(image.Point{}, image.Point{width, height})
	game.Set(14, 15)
	game.Set(15, 15)
	game.Set(17, 15)
	game.Set(18, 15)
	game.Set(13, 16)
	game.Set(16, 16)
	game.Set(14, 17)
	game.Set(15, 17)
	game.Set(17, 17)
	game.Set(18, 17)
	game.Set(13, 18)
	game.Set(16, 18)
	game.Set(14, 19)
	game.Set(15, 19)

	c.Add(game)
	game.Start()
}

func Mandelbrot(ctx context.Context, c *ledgrid.Canvas) {
	mandel := ledgrid.NewMandelbrot(image.Point{}, image.Point{width, height})
    mandel.SetDuration(40 * time.Second)
    mandel.RepeatCount = ledgrid.AnimationRepeatForever;
    mandel.AutoReverse = true
	c.Add(mandel)
	mandel.Start()
}


//----------------------------------------------------------------------------

func PaletteShader(ctx context.Context, c *ledgrid.Canvas) {
	var xMin, yMax float64
	var palName string = ledgrid.PaletteNames[0]

	pal := ledgrid.PaletteMap[palName]
	fader := ledgrid.NewPaletteFader(pal)
	aPal := ledgrid.NewPaletteFadeAnim(fader, pal, 2*time.Second)
	aPal.ValFunc = ledgrid.RandPalette()

	aPalTl := ledgrid.NewTimeline(10 * time.Second)
	aPalTl.Add(7*time.Second, aPal)
    aPalTl.Add(8*time.Second,
        ledgrid.NewTask(func(){
            log.Printf("Switching to palette '%s'", fader.Name())
        }))
	aPalTl.RepeatCount = ledgrid.AnimationRepeatForever

	aGrp := ledgrid.NewGroup()
	dPix := 2.0 / float64(max(c.Rect.Dx(), c.Rect.Dy())-1)
	ratio := float64(c.Rect.Dx()) / float64(c.Rect.Dy())
	if ratio > 1.0 {
		xMin = -1.0
		yMax = ratio * 1.0
	} else if ratio < 1.0 {
		xMin = ratio * -1.0
		yMax = 1.0
	} else {
		xMin = -1.0
		yMax = 1.0
	}

	y := yMax
	for row := range c.Rect.Dy() {
		x := xMin
		for col := range c.Rect.Dx() {
			pix := ledgrid.NewPixel(image.Point{col, row}, colors.Black)
			c.Add(pix)
			anim := ledgrid.NewShaderAnim(pix, fader, x, y, PlasmaShaderFunc)
			aGrp.Add(anim)
			x += dPix
		}
		y -= dPix
	}
	aGrp.Start()
	aPalTl.Start()
}

//----------------------------------------------------------------------------

// A color shader - the new thing people are talking about.
func ColorShader(ctx context.Context, c *ledgrid.Canvas) {
	var xMin, xMax, yMin, yMax, dx, dy float64

	randomList = make([]float64, width*height)
	for i := range width * height {
		randomList[i] = rand.Float64()
	}
	w, h := float64(width)/10.0, float64(height)/10.0
	xMin = -w / 2
	xMax = w / 2
	yMin = -h / 2
	yMax = h / 2
	dx = (xMax - xMin) / float64(width)
	dy = (yMax - yMin) / float64(height)
	i := 3

	aGrp := ledgrid.NewGroup()
	nPix := c.Rect.Dx() * c.Rect.Dy()
	idx := 0
	y := yMax
	for row := range c.Rect.Dy() {
		x := xMin
		for col := range c.Rect.Dx() {
			pix := ledgrid.NewPixel(image.Point{col, row}, colors.Black)
			c.Add(pix)
			anim := ledgrid.NewColorShaderAnim(pix, x, y, y, idx, nPix, ColorShaderList[i])
			idx += 1
			aGrp.Add(anim)
			x += dx
		}
		y -= dy
	}
	aGrp.Start()
}

var (

	//----------------------------------------------------------------------------

	PlasmaShaderFunc = func(t, x, y float64) float64 {
		v1 := f1(t, x, y, 5.0)           // old param: 1.2
		v2 := f2(t, x, y, 6.0, 2.0, 3.0) // old param: 1.6, 3.0, 1.5
		v3 := f3(t, x, y, 5.0, 5.0)      // old param: 5.0, 5.0
		v := (v1+v2+v3)/6.0 + 0.5
		return v
	}

	f1 = func(t, x, y, p1 float64) float64 {
		return math.Sin(x*p1 + t)
	}

	f2 = func(t, x, y, p1, p2, p3 float64) float64 {
		return math.Sin(p1*(x*math.Sin(t/p2)+y*math.Cos(t/p3)) + t)
	}

	f3 = func(t, x, y, p1, p2 float64) float64 {
		cx := 0.125*x + 0.5*math.Sin(t/p1)
		cy := 0.125*y + 0.5*math.Cos(t/p2)
		return math.Sin(math.Sqrt(100.0*(cx*cx+cy*cy)+1.0) + t)
	}

	randomList []float64

	//----------------------------------------------------------------------------

	ColorShaderList = []ledgrid.ColorShaderFunc{
		NyanCatShader,
		LavaLampShader,
		RandomShader,
		QuasicrystalShader,
	}

	NyanCatShader = func(t, x, y, z float64, idx, nPix int) colors.RGBA {
		y += myCos(x+0.2*z, 0, 1, 0, 0.6)
		z += myCos(x, 0, 1, 0, 0.3)
		x += myCos(y+z, 0, 1.5, 0, 0.2)

		x, y, z = y, z, x

		if idx%7 == 0 {
			x += float64((idx*123)%5) / float64(nPix) * 32.12
			y += float64((idx*137)%5) / float64(nPix) * 22.23
			z += float64((idx*147)%7) / float64(nPix) * 44.34
		}

		r := myCos(x, t/4.0, 2.0, 0.0, 1.0)
		g := myCos(y, t/4.0, 2.0, 0.0, 1.0)
		b := myCos(z, t/4.0, 2.0, 0.0, 1.0)
		r, g, b = contrast(r, g, b, 0.5, 1.5)

		fade := math.Pow(myCos(t-float64(idx)/float64(nPix), 0, 7, 0, 1), 20.0)
		r *= fade
		g *= fade
		b *= fade

		twinkleSpeed := 0.07
		twinkleDensity := 0.1
		_, twinkle := math.Modf(randomList[idx]*7 + t*twinkleSpeed)
		twinkle = abs(twinkle*2 - 1)
		twinkle = remap(twinkle, 0, 1, -1/twinkleDensity, 1.1)
		twinkle = clamp(twinkle, -0.5, 1.1)
		twinkle = math.Pow(twinkle, 5.0)
		twinkle *= fade
		twinkle = clamp(twinkle, -0.3, 1)
		r += twinkle
		g += twinkle
		b += twinkle

		r = clamp(r*256.0, 0.0, 255.0)
		g = clamp(g*256.0, 0.0, 255.0)
		b = clamp(b*256.0, 0.0, 255.0)

		return colors.RGBA{uint8(r), uint8(g), uint8(b), 0xff}
	}

	// Einer der Shader (oder dort: color functions) aus den Testprogrammen
	// von OpenPixelController.

	LavaLampShader = func(t, x, y, z float64, idx, nPix int) colors.RGBA {
		y += myCos(x+0.2*z, 0, 1, 0, 0.6)
		z += myCos(x, 0, 1, 0, 0.3)
		x += myCos(y+z, 0, 1.5, 0, 0.2)

		x, y, z = y, z, x

		r := myCos(x, t/4.0, 2, 0, 1)
		g := myCos(y, t/4.0, 2, 0, 1)
		b := myCos(z, t/4.0, 2, 0, 1)
		r, g, b = contrast(r, g, b, 0.5, 1.5)

		r2 := myCos(x, t/10.0+12.345, 3, 0, 1)
		g2 := myCos(y, t/10.0+24.536, 3, 0, 1)
		b2 := myCos(z, t/10.0+34.675, 3, 0, 1)
		clampDown := (r2 + g2 + b2) / 2.0
		clampDown = remap(clampDown, 0.8, 0.9, 0, 1)
		clampDown = clamp(clampDown, 0, 1)
		r *= clampDown
		g *= clampDown
		b *= clampDown

		g = g*0.6 + ((r+b)/2.0)*0.4

		r = clamp(r*256.0, 0.0, 255.0)
		g = clamp(g*256.0, 0.0, 255.0)
		b = clamp(b*256.0, 0.0, 255.0)

		return colors.RGBA{uint8(r), uint8(g), uint8(b), 0xff}
	}

	QuasicrystalShader = func(t, x, y, z float64, idx, nPix int) colors.RGBA {
		p := geom.Point{x, y}.Mul(1.0)
		bright := 0.0
		for i := 1.0; i <= 11.0; i += 1.0 {
			bright += wave(p, t/i)
		}
		bright = wrap(bright)

		return colors.RGBA{uint8(255 * bright), uint8(255 * bright), uint8(255 * bright), 0xFF}
	}

	BlinkPeriod = 11.5

	RandomShader = func(t, x, y, z float64, idx, nPix int) colors.RGBA {
		var col colors.RGBA

		blinkTime := BlinkPeriod * randomList[idx]
		relTime := math.Mod(t, BlinkPeriod)
		if abs(blinkTime-relTime) <= 0.1 {
			col = colors.OrangeRed
		} else {
			if relTime < blinkTime {
				relTime += BlinkPeriod
			}
			t := (relTime - blinkTime) / BlinkPeriod
			col = colors.OrangeRed.Interpolate(colors.Black, t)
		}
		return col
	}

	// Eine Sammlung von Farben-Hilfsfunktionen (ebenfalls aus dem Umfeld von
	// OpenPixelController).

	remap = func(x, minIn, maxIn, minOut, maxOut float64) float64 {
		t := (x - minIn) / (maxIn - minIn)
		return (1.0-t)*minOut + t*maxOut
	}

	clamp = func(x, lb, ub float64) float64 {
		return max(lb, min(ub, x))
	}

	myCos = func(x, off, period, lb, ub float64) float64 {
		val := math.Cos((x/period-off)*2.0*math.Pi)/2.0 + 0.5
		return val*(ub-lb) + lb
	}

	contrast = func(r0, g0, b0, center, scale float64) (r1, g1, b1 float64) {
		r1 = (r0-center)*scale + center
		g1 = (g0-center)*scale + center
		b1 = (b0-center)*scale + center
		return
	}

	wrap = func(x float64) float64 {
		return math.Abs(math.Mod(x, 2.0) - 1.0)
	}

	wave = func(p geom.Point, angle float64) float64 {
		dir := geom.Point{math.Cos(angle), math.Sin(angle)}
		return math.Cos(p.X*dir.X + p.Y*dir.Y)
	}
)
