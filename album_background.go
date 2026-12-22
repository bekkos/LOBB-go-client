package main

import (
	"image"
	"math"
	"time"

	"github.com/golang-gui/goui/core/geometry"
	"github.com/golang-gui/goui/core/signal"
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/platform/graphics"
	"github.com/golang-gui/goui/ui"
)

const albumBackgroundFade = 600 * time.Millisecond

type albumGradient struct {
	start, end         graphics.Color
	primary, secondary graphics.Color
}

type albumBackgroundView struct {
	ui.ViewBase[albumBackgroundView]
	gradient albumGradient
	playing  bool
}

// AlbumBackground wraps content in a gradient derived from the current cover.
// Rebuild this view when the cover or playback state changes.
func AlbumBackground(cover image.Image, playing bool, content ui.View) ui.View {
	background := &albumBackgroundView{gradient: coverGradient(cover), playing: playing}
	background.Self = background
	return ui.Overlay(background, ui.OverlayItem(content).Fill(true))
}

func (*albumBackgroundView) Mount(ui.BuildContext) gui.Widget {
	w := &albumBackgroundWidget{}
	w.ConnectMount(func() {
		if root := w.Root(); root != nil {
			w.frameHandles = signal.Handles{
				root.ConnectFrame(func(time.Time) {
					if w.animating() {
						w.RequestPaint()
					}
				}),
				root.ConnectAfterPaint(func(gui.Painter, geometry.Rectangle) {
					if w.animating() && gui.IsDrawable(w) {
						_ = root.RequestPaint()
					}
				}),
			}
		}
	})
	w.ConnectUnmount(func() {
		w.frameHandles.Disconnect()
		w.frameHandles = nil
	})
	return w
}

func (v *albumBackgroundView) Update(_ ui.BuildContext, widget gui.Widget) {
	w := widget.(*albumBackgroundWidget)
	now := time.Now()
	if !w.initialized {
		w.from, w.to = v.gradient, v.gradient
		w.initialized = true
	} else if w.to != v.gradient {
		w.from, w.to = w.gradientAt(now), v.gradient
		w.fadeStart = now
	} else if v.playing == !w.playStarted.IsZero() {
		return
	}
	if v.playing && w.playStarted.IsZero() {
		w.playStarted = now
	} else if !v.playing && !w.playStarted.IsZero() {
		w.playElapsed += now.Sub(w.playStarted)
		w.playStarted = time.Time{}
	}
	w.RequestPaint()
}

func (*albumBackgroundView) Unmount(ui.BuildContext, gui.Widget) {}

type albumBackgroundWidget struct {
	gui.WidgetBase
	from, to     albumGradient
	fadeStart    time.Time
	playStarted  time.Time
	playElapsed  time.Duration
	initialized  bool
	frameHandles signal.Handles
}

func (w *albumBackgroundWidget) animating() bool {
	return !w.fadeStart.IsZero() || !w.playStarted.IsZero()
}

func (w *albumBackgroundWidget) Paint(p gui.Painter) {
	size := w.Rect().Size
	now := time.Now()
	if now.Sub(w.fadeStart) >= albumBackgroundFade {
		w.fadeStart = time.Time{}
	}
	gradient := w.gradientAt(now)
	elapsed := w.playElapsed
	if !w.playStarted.IsZero() {
		elapsed += now.Sub(w.playStarted)
	}
	const driftPeriod = 36 * time.Second
	phase := 2 * math.Pi * float64(elapsed%driftPeriod) / float64(driftPeriod)
	swing := float32(math.Sin(phase))
	arc := float32(1-math.Cos(phase)) / 2
	p.FillRect(geometry.Rectangle{Size: size}, graphics.LinearGradient{
		Start:      geometry.Point{X: size.Width * .08 * swing},
		End:        geometry.Point{X: size.Width * (1 - .11*arc), Y: size.Height * (1 + .08*swing)},
		StartColor: gradient.start,
		EndColor:   gradient.end,
	})
	scale := max(size.Height, size.Width*.55)
	midTone := blendAlbumColor(gradient.primary, gradient.secondary, .48)
	coolTone := blendAlbumColor(gradient.secondary, graphics.RGB(92, 106, 141), .55)
	drawAlbumGlow(p, size.Width*(.14+.19*arc), size.Height*(.22+.10*swing),
		scale*.29, gradient.primary, 100, phase, 0)
	drawAlbumGlow(p, size.Width*(.86-.18*arc), size.Height*(.76-.11*swing),
		scale*.33, gradient.secondary, 105, phase, 1.6)
	drawAlbumGlow(p, size.Width*(.69+.09*swing), size.Height*(.12+.14*arc),
		scale*.25, midTone, 78, phase, 3)
	drawAlbumGlow(p, size.Width*(.28-.09*swing), size.Height*(.87-.13*arc),
		scale*.27, coolTone, 72, phase, 4.5)
}

const (
	albumGlowResolution = 192
	albumGlowAngles     = 256
)

type albumGlowSample struct {
	distance float32
	angle    uint8
}

// Reuse the polar coordinates across frames and emitters.
var albumGlowGrid = func() [albumGlowResolution * albumGlowResolution]albumGlowSample {
	var grid [albumGlowResolution * albumGlowResolution]albumGlowSample
	for i := range grid {
		x := (float64(i%albumGlowResolution)+.5)*2/albumGlowResolution - 1
		y := (float64(i/albumGlowResolution)+.5)*2/albumGlowResolution - 1
		angle := math.Atan2(y, x) * albumGlowAngles / (2 * math.Pi)
		grid[i] = albumGlowSample{
			distance: float32(math.Hypot(x, y)),
			angle:    uint8(int(math.Round(angle)) & (albumGlowAngles - 1)),
		}
	}
	return grid
}()

func drawAlbumGlow(p gui.Painter, x, y, radius float32, tone graphics.Color, opacity uint8, phase, offset float64) {
	if radius <= 0 {
		return
	}

	// The inner and outer contours morph at different phases. Interpolating
	// between them lets the glow change shape throughout its falloff.
	outer := albumGlowContour(phase+offset, offset)
	inner := albumGlowContour(phase+offset+1.25, offset)
	pixels := image.NewRGBA(image.Rect(0, 0, albumGlowResolution, albumGlowResolution))
	dither := [4][4]float32{
		{0, 8, 2, 10},
		{12, 4, 14, 6},
		{3, 11, 1, 9},
		{15, 7, 13, 5},
	}
	for i, sample := range &albumGlowGrid {
		outerRadius := outer[sample.angle]
		if sample.distance >= outerRadius {
			continue
		}
		inward := 1 - sample.distance/outerRadius
		contour := outerRadius + (inner[sample.angle]-outerRadius)*inward
		t := max(0, 1-sample.distance/contour)

		// Smoothstep has no hard edge. Dither the final byte conversion
		// so even faint colors don't form visible opacity bands.
		alpha := float32(opacity) * t * t * (3 - 2*t)
		threshold := (dither[(i/albumGlowResolution)%4][i%4] + .5) / 16
		pixel := pixels.Pix[i*4 : i*4+4]
		pixel[0] = uint8(tone.R*alpha + threshold)
		pixel[1] = uint8(tone.G*alpha + threshold)
		pixel[2] = uint8(tone.B*alpha + threshold)
		pixel[3] = uint8(alpha + threshold)
	}

	img, err := p.NewImage(pixels)
	if err != nil {
		return
	}
	defer img.Destroy()
	halfSize := radius * 3
	p.DrawImage(geometry.Rect(x-halfSize, y-halfSize, 2*halfSize, 2*halfSize), img)
}

func albumGlowContour(morph, offset float64) [albumGlowAngles]float32 {
	stretch := .10 + .29*(1+math.Cos(morph))/2
	lobes := .04 + .22*(1-math.Cos(morph))/2
	lean := .19 * math.Sin(morph)
	axis := offset + .85*math.Sin(morph)
	lobeAngle := .5*offset + .55*math.Sin(morph-.8)

	var contour [albumGlowAngles]float32
	for i := range contour {
		angle := 2 * math.Pi * float64(i) / albumGlowAngles
		contour[i] = .6 * float32(1+
			stretch*math.Cos(2*(angle-axis))+
			lobes*math.Cos(3*(angle-lobeAngle))+
			lean*math.Sin(angle-offset))
	}
	return contour
}
func (w *albumBackgroundWidget) gradientAt(now time.Time) albumGradient {
	if w.fadeStart.IsZero() {
		return w.to
	}
	progress := min(1, max(0, float32(now.Sub(w.fadeStart))/float32(albumBackgroundFade)))
	progress = progress * progress * (3 - 2*progress)
	return albumGradient{
		start:     blendAlbumColor(w.from.start, w.to.start, progress),
		end:       blendAlbumColor(w.from.end, w.to.end, progress),
		primary:   blendAlbumColor(w.from.primary, w.to.primary, progress),
		secondary: blendAlbumColor(w.from.secondary, w.to.secondary, progress),
	}
}

func blendAlbumColor(from, to graphics.Color, amount float32) graphics.Color {
	return graphics.Color{
		R: from.R + (to.R-from.R)*amount,
		G: from.G + (to.G-from.G)*amount,
		B: from.B + (to.B-from.B)*amount,
		A: 1,
	}
}

func coverGradient(cover image.Image) albumGradient {
	primary, secondary := coverAccentColors(cover)
	mute := func(tone graphics.Color) graphics.Color {
		luma := .2126*tone.R + .7152*tone.G + .0722*tone.B
		gray := graphics.Color{R: luma, G: luma, B: luma, A: 1}
		muted := blendAlbumColor(blendAlbumColor(tone, gray, .35), graphics.RGB(36, 40, 53), .24)
		// Lift dark accents without making already-bright cover colors stronger.
		const minimumPeak = .48
		peak := max(muted.R, muted.G, muted.B)
		lift := max(0, minimumPeak-peak) / max(1-peak, .01)
		return blendAlbumColor(muted, graphics.RGB(255, 255, 255), lift)
	}
	primary, secondary = mute(primary), mute(secondary)
	return albumGradient{
		start:     blendAlbumColor(graphics.RGB(12, 14, 22), primary, .32),
		end:       blendAlbumColor(graphics.RGB(5, 7, 14), secondary, .16),
		primary:   primary,
		secondary: secondary,
	}
}

func coverAccentColors(cover image.Image) (graphics.Color, graphics.Color) {
	primary, secondary := graphics.RGB(57, 74, 105), graphics.RGB(83, 58, 101)
	if cover == nil || cover.Bounds().Empty() {
		return primary, secondary
	}

	// Group similar colors so small colorful details can survive large neutral areas.
	const samples, levels = 32, 8
	type colorBucket struct{ r, g, b, weight float32 }
	var buckets [levels * levels * levels]colorBucket
	bounds := cover.Bounds()
	for row := range samples {
		y := bounds.Min.Y + (2*row+1)*bounds.Dy()/(2*samples)
		for col := range samples {
			x := bounds.Min.X + (2*col+1)*bounds.Dx()/(2*samples)
			r, g, b, a := cover.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			weight := float32(a) / 65535
			red, green, blue := float32(r)/float32(a), float32(g)/float32(a), float32(b)/float32(a)
			index := min(levels-1, int(red*levels))*levels*levels +
				min(levels-1, int(green*levels))*levels + min(levels-1, int(blue*levels))
			bucket := &buckets[index]
			bucket.r += red * weight
			bucket.g += green * weight
			bucket.b += blue * weight
			bucket.weight += weight
		}
	}

	type paletteColor struct {
		tone  graphics.Color
		score float32
	}
	var palette [len(buckets)]paletteColor
	var bestScore float32
	for i, bucket := range buckets {
		if bucket.weight == 0 {
			continue
		}
		r, g, b := bucket.r/bucket.weight, bucket.g/bucket.weight, bucket.b/bucket.weight
		chroma := max(r, g, b) - min(r, g, b)
		score := bucket.weight * (.04 + chroma*chroma*4 + max(r, g, b)*.12)
		palette[i] = paletteColor{tone: graphics.Color{R: r, G: g, B: b, A: 1}, score: score}
		if score > bestScore {
			primary, bestScore = palette[i].tone, score
		}
	}
	if bestScore == 0 {
		return primary, secondary
	}

	// A monochrome cover still gets a visible change in brightness.
	secondary = blendAlbumColor(primary, graphics.RGB(210, 215, 225), .38)
	var accentScore float32
	for _, entry := range palette {
		dr, dg, db := entry.tone.R-primary.R, entry.tone.G-primary.G, entry.tone.B-primary.B
		distance := dr*dr + dg*dg + db*db
		if score := entry.score * distance; distance >= .09 && score > accentScore {
			secondary, accentScore = entry.tone, score
		}
	}
	return primary, secondary
}
