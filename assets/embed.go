package assets

import (
	"bytes"
	_ "embed"
	"github.com/golang/freetype/truetype"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"golang.org/x/image/font"
	"image"
)

const (
	sampleRate = 44100
)

type Asset struct {
	Sprite *ebiten.Image
	Bounds image.Rectangle
}

//go:embed player.png
var player []byte

//go:embed green.png
var green []byte

//go:embed red.png
var red []byte

//go:embed yellow.png
var yellow []byte

//go:embed cyan.png
var blue []byte

//go:embed projectile.png
var projectile []byte

//go:embed bomb.png
var bomb []byte

//go:embed PressStart2P-Regular.ttf
var PressStart2P []byte

//go:embed shoot.wav
var shootSound []byte

//go:embed intro.mp3
var song []byte

//go:embed thud.mp3
var thud []byte

//go:embed explosion.wav
var explosion []byte

func (a Asset) GetRect() image.Rectangle {
	return a.Bounds
}

// playerScale is how much bigger the ship is drawn than its 40x25 sprite.
const playerScale = 1.5

func GetPlayer() Asset     { return neonAsset("player", player, Cyan, false, playerScale) }
func GetGreen() Asset      { return neonAsset("green", green, Green, false, 1) }
func GetRed() Asset        { return neonAsset("red", red, Pink, false, 1) }
func GetYellow() Asset     { return neonAsset("yellow", yellow, Yellow, false, 1) }
func GetCyan() Asset       { return neonAsset("cyan", blue, Violet, false, 1) }
func GetProjectile() Asset { return neonAsset("projectile", projectile, Cyan, true, 1) }
func GetBomb() Asset       { return neonAsset("bomb", bomb, Orange, true, 1) }

func GetFont(size float64) (font.Face, error) {
	f, err := truetype.Parse(PressStart2P)
	if err != nil {
		return nil, err
	}
	face := truetype.NewFace(f, &truetype.Options{
		Size: size,
	})
	return face, nil
}

func GetShootSound() *wav.Stream {
	w, _ := wav.DecodeWithSampleRate(sampleRate, bytes.NewReader(shootSound))
	return w
}

func GetSong() *mp3.Stream {
	w, _ := mp3.DecodeWithSampleRate(sampleRate, bytes.NewReader(song))
	return w
}

func GetThud() *mp3.Stream {
	w, _ := mp3.DecodeWithSampleRate(sampleRate, bytes.NewReader(thud))
	return w
}

func GetExplosion() *wav.Stream {
	w, _ := wav.DecodeWithSampleRate(sampleRate, bytes.NewReader(explosion))
	return w
}
