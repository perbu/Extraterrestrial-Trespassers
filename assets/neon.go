package assets

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font"
)

// The neon palette.
var (
	Cyan   = color.RGBA{R: 51, G: 242, B: 255, A: 255}
	Pink   = color.RGBA{R: 255, G: 64, B: 204, A: 255}
	Green  = color.RGBA{R: 89, G: 255, B: 115, A: 255}
	Orange = color.RGBA{R: 255, G: 140, B: 38, A: 255}
	Yellow = color.RGBA{R: 255, G: 230, B: 89, A: 255}
	Violet = color.RGBA{R: 153, G: 102, B: 255, A: 255}
	Ice    = color.RGBA{R: 128, G: 184, B: 255, A: 255} // cold blue-white, for the HUD
)

// Hot pushes c toward white by f (0..1), like the core of a neon tube.
func Hot(c color.RGBA, f float64) color.RGBA {
	mix := func(v uint8) uint8 { return uint8(float64(v) + (255-float64(v))*f) }
	return color.RGBA{R: mix(c.R), G: mix(c.G), B: mix(c.B), A: 255}
}

// Dim scales the brightness of c by f (0..1).
func Dim(c color.RGBA, f float64) color.RGBA {
	return color.RGBA{R: uint8(float64(c.R) * f), G: uint8(float64(c.G) * f), B: uint8(float64(c.B) * f), A: 255}
}

var neonCache = map[string]Asset{}

// neonAsset decodes a sprite once, scales it, and repaints it as a neon tube in col.
func neonAsset(name string, data []byte, col color.RGBA, solid bool, scale float64) Asset {
	if a, ok := neonCache[name]; ok {
		return a
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		panic(err)
	}
	if scale != 1 {
		img = enlarge(img, scale)
	}
	a := Asset{
		Sprite: ebiten.NewImageFromImage(neonize(img, col, solid)),
		Bounds: img.Bounds(),
	}
	neonCache[name] = a
	return a
}

// enlarge scales src by nearest neighbour. Doing it before neonize keeps the outline thin.
func enlarge(src image.Image, scale float64) image.Image {
	b := src.Bounds()
	w, h := int(float64(b.Dx())*scale), int(float64(b.Dy())*scale)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, src.At(b.Min.X+int(float64(x)/scale), b.Min.Y+int(float64(y)/scale)))
		}
	}
	return dst
}

// neonize keeps the silhouette of src and repaints it: a three pixel outline in col with a
// white-hot middle, around a dark tinted body. With solid the whole inside is white-hot.
// The image keeps its size, so collision bounds are unchanged; the halo comes from the bloom.
func neonize(src image.Image, col color.RGBA, solid bool) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	inside := func(x, y int) bool {
		if x < 0 || y < 0 || x >= w || y >= h {
			return false
		}
		_, _, _, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
		return a > 0x7fff
	}
	// depth is how far a pixel is from the edge of the shape: 1 on the rim, up to 4.
	depth := func(x, y int) int {
		for d := 1; d < 4; d++ {
			for dy := -d; dy <= d; dy++ {
				for dx := -d; dx <= d; dx++ {
					if !inside(x+dx, y+dy) {
						return d
					}
				}
			}
		}
		return 4
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if !inside(x, y) {
				continue
			}
			var c color.RGBA
			switch d := depth(x, y); {
			case d == 1:
				c = col
			case solid:
				c = Hot(col, 1)
			case d == 2:
				c = Hot(col, 0.7)
			case d == 3:
				c = col
			default:
				c = Dim(col, 0.16)
			}
			dst.SetRGBA(x, y, c)
		}
	}
	return dst
}

var sparkImage, glowImage *ebiten.Image

const (
	SparkSize = 16
	GlowSize  = 64
)

// GetSpark returns a white glowing square pixel, to be tinted and drawn additively.
func GetSpark() *ebiten.Image {
	if sparkImage == nil {
		sparkImage = radial(SparkSize, func(dx, dy float64) float64 {
			// Distance to a 4x4 square core, then a soft halo around it.
			d := math.Max(math.Max(math.Abs(dx), math.Abs(dy))-2, 0)
			if d == 0 {
				return 1
			}
			return 0.55 * math.Exp(-d*d/6)
		})
	}
	return sparkImage
}

// GetGlow returns a soft white blob of light, to be tinted and drawn additively.
func GetGlow() *ebiten.Image {
	if glowImage == nil {
		glowImage = radial(GlowSize, func(dx, dy float64) float64 {
			return math.Exp(-(dx*dx + dy*dy) / (2 * 10 * 10))
		})
	}
	return glowImage
}

// radial renders a size x size white image whose alpha is f(offset from the centre).
func radial(size int, f func(dx, dy float64) float64) *ebiten.Image {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	mid := float64(size) / 2
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			v := uint8(255 * math.Min(1, f(float64(x)+0.5-mid, float64(y)+0.5-mid)))
			img.SetRGBA(x, y, color.RGBA{R: v, G: v, B: v, A: v})
		}
	}
	return ebiten.NewImageFromImage(img)
}

// NeonText draws s as a neon sign: col spread out by spread pixels, with a white-hot core.
func NeonText(dst *ebiten.Image, s string, face font.Face, x, y, spread int, col color.RGBA) {
	for _, o := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		text.Draw(dst, s, face, x+o[0]*spread, y+o[1]*spread, col)
	}
	text.Draw(dst, s, face, x, y, Hot(col, 0.75))
}
