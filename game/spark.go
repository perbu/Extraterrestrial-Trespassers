package game

import (
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/perbu/extraterrestrial_trespassers/assets"
)

const (
	maxSparks = 4000
	tickTime  = 1.0 / 60
)

// rgb is a colour with components in 0..1.
type rgb struct{ r, g, b float64 }

var white = rgb{1, 1, 1}

func fromColor(c color.RGBA) rgb {
	return rgb{float64(c.R) / 255, float64(c.G) / 255, float64(c.B) / 255}
}

// hue is a fully bright colour at h on the colour wheel (1 = full turn).
func hue(h, saturation float64) rgb {
	h = (h - math.Floor(h)) * 6
	x := 1 - math.Abs(math.Mod(h, 2)-1)
	lo := 1 - saturation
	x = lo + x*saturation
	switch int(h) {
	case 0:
		return rgb{1, x, lo}
	case 1:
		return rgb{x, 1, lo}
	case 2:
		return rgb{lo, 1, x}
	case 3:
		return rgb{lo, x, 1}
	case 4:
		return rgb{x, lo, 1}
	default:
		return rgb{1, lo, x}
	}
}

// shifted moves c around the colour wheel by amount (1 = full turn), at full brightness.
func (c rgb) shifted(amount float64) rgb {
	hi := math.Max(c.r, math.Max(c.g, c.b))
	lo := math.Min(c.r, math.Min(c.g, c.b))
	if hi-lo < 0.05 {
		return c // grey has no hue to shift
	}
	var h float64
	switch hi {
	case c.r:
		h = math.Mod((c.g-c.b)/(hi-lo), 6)
	case c.g:
		h = (c.b-c.r)/(hi-lo) + 2
	default:
		h = (c.r-c.g)/(hi-lo) + 4
	}
	return hue(h/6+amount, (hi-lo)/hi)
}

// hot pushes c toward white by f.
func (c rgb) hot(f float64) rgb {
	return rgb{c.r + (1-c.r)*f, c.g + (1-c.g)*f, c.b + (1-c.b)*f}
}

// spark is one glowing pixel. Velocities are in pixels per second.
type spark struct {
	x, y, vx, vy  float64
	life, maxLife float64 // seconds
	drag          float64 // fraction of its speed kept after one second
	size          float64
	phase         float64 // offsets the twinkle so neighbours do not pulse together
	col           rgb
}

// blastRing is a circle that snaps outward and fades.
type blastRing struct {
	x, y, radius float64
	age          float64
	col          rgb
}

const blastRingLife = 0.35

// emitSpark adds a spark flying at speed in direction angle (radians, 0 = right, y down).
func (g *Game) emitSpark(x, y, angle, speed float64, col rgb, life, drag, size float64) {
	if len(g.sparks) >= maxSparks {
		return
	}
	g.sparks = append(g.sparks, spark{
		x: x, y: y,
		vx: math.Cos(angle) * speed, vy: math.Sin(angle) * speed,
		life: life, maxLife: life, drag: drag, size: size,
		phase: rand.Float64() * 2 * math.Pi,
		col:   col,
	})
}

func between(lo, hi float64) float64 { return lo + rand.Float64()*(hi-lo) }

// sparkColor picks a tint for a burst: mostly col nudged around the wheel, sometimes near white.
func sparkColor(col rgb) rgb {
	if rand.Intn(5) == 0 {
		return col.hot(0.7)
	}
	return col.shifted(between(-0.08, 0.08))
}

// burst is a sharp flash of sparks in all directions, plus as many slow embers that hang
// around after it.
func (g *Game) burst(x, y float64, col rgb, count int, speed, life float64) {
	for i := 0; i < count; i++ {
		g.emitSpark(x, y, between(0, 2*math.Pi), speed*between(0.25, 1), sparkColor(col),
			life*between(0.5, 1), 0.15, between(0.6, 1.25))
	}
	g.embers(x, y, col, count, speed, life)
}

func (g *Game) embers(x, y float64, col rgb, count int, speed, life float64) {
	for i := 0; i < count; i++ {
		g.emitSpark(x, y, between(0, 2*math.Pi), speed*between(0.08, 0.45), sparkColor(col),
			life*between(1.5, 3.5), 0.45, between(0.45, 1.0))
	}
}

// splash is a burst thrown mostly upward, tilted by bias (radians, 0 = straight up).
func (g *Game) splash(x, y float64, col rgb, count int, speed, life, bias float64) {
	for i := 0; i < count; i++ {
		g.emitSpark(x, y, generateDirection(bias)-math.Pi/2, speed*between(0.25, 1), sparkColor(col),
			life*between(0.5, 1), 0.15, between(0.6, 1.25))
	}
	g.embers(x, y, col, count, speed, life)
}

func (g *Game) ring(x, y, radius float64, col rgb) {
	g.rings = append(g.rings, blastRing{x: x, y: y, radius: radius, col: col})
}

// trail leaves a wake of pixels behind a shot that moved `step` pixels down this tick
// (negative for up).
func (g *Game) trail(x, y, step float64, col rgb, count int, life float64) {
	for i := 0; i < count; i++ {
		hot := rand.Intn(6) == 0
		c, size := col, between(0.4, 0.9)
		if hot {
			c, size = col.hot(0.75), between(1.1, 1.5)
		}
		g.emitSpark(x+between(-3, 3), y-step*rand.Float64(), between(0, 2*math.Pi), between(8, 75),
			c, life*between(0.4, 1.2), 0.45, size)
	}
}

// UpdateEffects moves the sparks and rings. It keeps running while the game is frozen.
func (g *Game) UpdateEffects() {
	for i := len(g.sparks) - 1; i >= 0; i-- {
		s := &g.sparks[i]
		s.life -= tickTime
		if s.life <= 0 {
			g.sparks[i] = g.sparks[len(g.sparks)-1]
			g.sparks = g.sparks[:len(g.sparks)-1]
			continue
		}
		s.x += s.vx * tickTime
		s.y += s.vy * tickTime
		k := math.Pow(s.drag, tickTime)
		s.vx *= k
		s.vy *= k
	}
	live := g.rings[:0]
	for _, r := range g.rings {
		r.age += tickTime
		if r.age < blastRingLife {
			live = append(live, r)
		}
	}
	g.rings = live
}

func (g *Game) drawEffects(screen *ebiten.Image) {
	img := assets.GetSpark()
	for i := range g.sparks {
		s := &g.sparks[i]
		// Full brightness for the first half of its life, then a twinkling fade.
		t := s.life / s.maxLife
		alpha := math.Min(1, t*2.2) * (0.8 + 0.2*math.Sin(s.phase+s.life*14))
		scale := s.size * (0.6 + 0.4*math.Min(1, t*2))
		drawLight(screen, img, assets.SparkSize, s.x, s.y, scale, s.col, alpha)
	}
	for _, r := range g.rings {
		t := r.age / blastRingLife
		grow := math.Min(1, 0.2+0.8*r.age/0.25)
		a := 1 - t
		c := color.RGBA{R: uint8(255 * r.col.r * a), G: uint8(255 * r.col.g * a), B: uint8(255 * r.col.b * a), A: uint8(255 * a)}
		vector.StrokeCircle(screen, float32(r.x), float32(r.y), float32(r.radius*grow), 4, c, true)
	}
}

// drawGlow adds a soft blob of coloured light of the given radius, centred on (x, y).
func drawGlow(screen *ebiten.Image, x, y, radius float64, col rgb, alpha float64) {
	drawLight(screen, assets.GetGlow(), assets.GlowSize, x, y, radius/(assets.GlowSize/2), col, alpha)
}

// drawLight draws a white light texture centred on (x, y), tinted and added to the screen.
func drawLight(screen, img *ebiten.Image, size int, x, y, scale float64, col rgb, alpha float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-float64(size)/2, -float64(size)/2)
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.Filter = ebiten.FilterLinear
	op.Blend = ebiten.BlendLighter
	op.ColorScale.Scale(float32(col.r*alpha), float32(col.g*alpha), float32(col.b*alpha), float32(alpha))
	screen.DrawImage(img, op)
}

func generateDirection(bias float64) float64 {
	ran := skewedRandom() * (math.Pi / 2) // a random value between 0 and pi/2
	if rand.Intn(2) == 0 {
		ran = -ran
	}
	return ran + bias
}

// skewedRandom returns a random number between 0 and 1, skewed towards 0.
func skewedRandom() float64 {
	lambda := 8.0 // Adjust lambda to control the skewness (higher values skew more towards 0)
	return rand.ExpFloat64() / lambda
}
