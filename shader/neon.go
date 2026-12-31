package shader

import (
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

// backdropKage draws a fine grid over a twinkling starfield. Shock (x, y in pixels, age in
// seconds, strength) sends a ring out that warps and lights up the grid.
var backdropKage = []byte(`
//kage:unit pixels

package main

var Time float
var Size vec2
var Shock vec4

func gridLine(p vec2, cell float, width float) float {
	g := abs(fract(p/cell+0.5)-0.5) * cell
	d := min(g.x, g.y)
	return 1.0 - smoothstep(0.0, width, d)
}

func hash(p vec2) float {
	return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453)
}

// One possible star per cell; density is the fraction of cells that have one.
func stars(p vec2, cell float, density float, time float) float {
	id := floor(p / cell)
	h := hash(id)
	at := (vec2(hash(id+7.3), hash(id+19.1)) - 0.5) * 0.8
	d := length(fract(p/cell)-0.5-at) * cell
	twinkle := 0.6 + 0.4*sin(time*(0.6+h*2.5)+h*40.0)
	return step(1.0-density, h) * (1.0 - smoothstep(0.0, 1.5, d)) * twinkle
}

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	p0 := dstPos.xy - imageDstOrigin()

	// Shockwave: an expanding ring that pushes grid lines outward.
	toP := p0 - Shock.xy
	dist := length(toP)
	age := Shock.z
	x := (dist - age*1100.0) / 70.0
	ring := exp(-x*x) * Shock.w * exp(-age*1.6)
	p := p0 - (toP/max(dist, 0.001))*ring*22.0

	minor := gridLine(p, 20.0, 1.1)
	major := gridLine(p, 100.0, 1.5)
	pulse := 0.5 + 0.5*sin(Time*1.2-length(p0/Size-0.5)*7.0)

	col := vec3(0.085, 0.10, 0.17)*minor*(0.7+0.3*pulse) + vec3(0.10, 0.13, 0.24)*major
	col += (minor + major*0.6) * ring * vec3(0.45, 0.6, 1.0)
	col += vec3(0.006, 0.008, 0.022)

	// Stars drift with the shockwave too; they sit dim behind the grid.
	sky := vec3(0.75, 0.85, 1.0)*stars(p, 34.0, 0.22, Time) +
		vec3(1.0, 0.8, 0.95)*stars(p+311.0, 71.0, 0.3, Time)*1.4
	col += sky * 0.3

	return vec4(col, 1.0)
}
`)

// blurKage is one direction of a separable 9-tap Gaussian (sigma = 2 texels).
var blurKage = []byte(`
//kage:unit pixels

package main

var Dir vec2

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	c := imageSrc0At(srcPos) * 0.2042
	c += (imageSrc0At(srcPos+Dir) + imageSrc0At(srcPos-Dir)) * 0.1802
	c += (imageSrc0At(srcPos+Dir*2.0) + imageSrc0At(srcPos-Dir*2.0)) * 0.1238
	c += (imageSrc0At(srcPos+Dir*3.0) + imageSrc0At(srcPos-Dir*3.0)) * 0.0663
	c += (imageSrc0At(srcPos+Dir*4.0) + imageSrc0At(srcPos-Dir*4.0)) * 0.0276
	return c
}
`)

// postKage is the final full-screen pass: chromatic aberration toward the edges, faint
// scanlines, vignette.
var postKage = []byte(`
//kage:unit pixels

package main

var Aberration float
var Scanlines float

// Bilinear sample; image lookups in a shader are nearest-neighbour otherwise.
func lin(p vec2) vec3 {
	q := p - 0.5
	f := fract(q)
	b := floor(q) + 0.5
	top := mix(imageSrc0At(b).rgb, imageSrc0At(b+vec2(1.0, 0.0)).rgb, f.x)
	bottom := mix(imageSrc0At(b+vec2(0.0, 1.0)).rgb, imageSrc0At(b+vec2(1.0, 1.0)).rgb, f.x)
	return mix(top, bottom, f.y)
}

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	size := imageSrc0Size()
	uv := (srcPos - imageSrc0Origin()) / size
	c := uv - 0.5
	ca := c * Aberration * size

	col := vec3(lin(srcPos+ca).r, imageSrc0At(srcPos).g, lin(srcPos-ca).b)

	col *= 1.0 - Scanlines + Scanlines*sin(uv.y*size.y*3.14159265)

	vig := 1.0 - smoothstep(0.35, 0.95, length(c*vec2(1.0, 0.85)))
	col *= mix(0.55, 1.0, vig)

	return vec4(col, 1.0)
}
`)

const (
	bloomTight = 1.0 // strength of the sigma-4 blur added back on top
	bloomWide  = 1.0 // strength of the sigma-16 blur
	aberration = 0.003
	scanlines  = 0.04
)

// Neon is the whole look: a grid/starfield backdrop, a two-radius bloom that makes
// everything bleed light, and a light CRT pass on top.
type Neon struct {
	backdrop, blur, post *ebiten.Shader

	composite          *ebiten.Image // the frame plus its bloom, full size
	half, halfTmp      *ebiten.Image // tight blur, 1/2 size
	quarter            *ebiten.Image // downsampling step
	eighth, eighthTmp  *ebiten.Image // wide blur, 1/8 size
	width, height      int
	tick               int
	shockX, shockY     float32
	shockAge, shockStr float32
	shake              float64
}

func NewNeon(width, height int) (*Neon, error) {
	n := &Neon{width: width, height: height, shockAge: 99}
	var err error
	if n.backdrop, err = ebiten.NewShader(backdropKage); err != nil {
		return nil, err
	}
	if n.blur, err = ebiten.NewShader(blurKage); err != nil {
		return nil, err
	}
	if n.post, err = ebiten.NewShader(postKage); err != nil {
		return nil, err
	}
	n.composite = ebiten.NewImage(width, height)
	n.half = ebiten.NewImage(width/2, height/2)
	n.halfTmp = ebiten.NewImage(width/2, height/2)
	n.quarter = ebiten.NewImage(width/4, height/4)
	n.eighth = ebiten.NewImage(width/8, height/8)
	n.eighthTmp = ebiten.NewImage(width/8, height/8)
	return n, nil
}

// Update advances the effect clocks. Call it once per tick, frozen or not.
func (n *Neon) Update() {
	n.tick++
	n.shockAge += 1.0 / 60
	if n.shake > 0 {
		n.shake -= 50.0 / 60
	}
}

// Shock starts a shockwave in the backdrop at (x, y). Strength is 0..1.
func (n *Neon) Shock(x, y, strength float64) {
	n.shockX, n.shockY = float32(x), float32(y)
	n.shockAge = 0
	n.shockStr = float32(strength)
}

// Shake jolts the whole picture by up to amount pixels, decaying quickly.
func (n *Neon) Shake(amount float64) {
	if amount > n.shake {
		n.shake = amount
	}
}

// DrawBackdrop fills dst with the grid and stars. Draw the scene on top of it.
func (n *Neon) DrawBackdrop(dst *ebiten.Image) {
	op := &ebiten.DrawRectShaderOptions{}
	op.Blend = ebiten.BlendCopy
	op.Uniforms = map[string]any{
		"Time":  float32(n.tick) / 60,
		"Size":  []float32{float32(n.width), float32(n.height)},
		"Shock": []float32{n.shockX, n.shockY, n.shockAge, n.shockStr},
	}
	dst.DrawRectShader(n.width, n.height, n.backdrop, op)
}

// Apply blooms buffer and draws it to screen through the CRT pass.
func (n *Neon) Apply(screen *ebiten.Image, buffer *ebiten.Image) error {
	n.composite.Clear()
	op := &ebiten.DrawImageOptions{}
	if n.shake > 0.1 {
		op.GeoM.Translate((rand.Float64()*2-1)*n.shake, (rand.Float64()*2-1)*n.shake)
	}
	n.composite.DrawImage(buffer, op)

	// Tight glow: sigma 2 at half size is sigma 4 on screen.
	scaleInto(n.half, n.composite, ebiten.BlendCopy, 1)
	n.blurInto(n.halfTmp, n.half, 1, 0)
	n.blurInto(n.half, n.halfTmp, 0, 1)

	// Wide glow: the same blur at an eighth of the size is sigma 16.
	scaleInto(n.quarter, n.half, ebiten.BlendCopy, 1)
	scaleInto(n.eighth, n.quarter, ebiten.BlendCopy, 1)
	n.blurInto(n.eighthTmp, n.eighth, 1, 0)
	n.blurInto(n.eighth, n.eighthTmp, 0, 1)

	scaleInto(n.composite, n.half, ebiten.BlendLighter, bloomTight)
	scaleInto(n.composite, n.eighth, ebiten.BlendLighter, bloomWide)

	sop := &ebiten.DrawRectShaderOptions{}
	sop.Images[0] = n.composite
	sop.Uniforms = map[string]any{
		"Aberration": float32(aberration),
		"Scanlines":  float32(scanlines),
	}
	screen.DrawRectShader(n.width, n.height, n.post, sop)
	return nil
}

func (n *Neon) blurInto(dst, src *ebiten.Image, dx, dy float32) {
	op := &ebiten.DrawRectShaderOptions{}
	op.Blend = ebiten.BlendCopy
	op.Images[0] = src
	op.Uniforms = map[string]any{"Dir": []float32{dx, dy}}
	b := src.Bounds()
	dst.DrawRectShader(b.Dx(), b.Dy(), n.blur, op)
}

// scaleInto stretches src over all of dst with linear filtering, at brightness k.
func scaleInto(dst, src *ebiten.Image, blend ebiten.Blend, k float32) {
	op := &ebiten.DrawImageOptions{}
	d, s := dst.Bounds(), src.Bounds()
	op.GeoM.Scale(float64(d.Dx())/float64(s.Dx()), float64(d.Dy())/float64(s.Dy()))
	op.Filter = ebiten.FilterLinear
	op.Blend = blend
	op.ColorScale.ScaleAlpha(k)
	dst.DrawImage(src, op)
}
