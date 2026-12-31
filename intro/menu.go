package intro

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/perbu/extraterrestrial_trespassers/assets"
	"github.com/perbu/extraterrestrial_trespassers/state"
	"golang.org/x/image/font"
	"math"
)

type intro struct {
	menuOptions      []string
	currentSelection int
	face             font.Face
	titleFace        font.Face
	tick             int
	state            *state.Global
	mode             mode
}

type mode int

const (
	menu mode = iota
	credits
)

func newMenu(state *state.Global) *intro {
	face, err := assets.GetFont(optionSize)
	if err != nil {
		panic(err)
	}
	titleFace, err := assets.GetFont(titleSize)
	if err != nil {
		panic(err)
	}
	return &intro{
		menuOptions: []string{"Start Game", "Credits", "Quit"},
		face:        face,
		titleFace:   titleFace,
		state:       state,
	}
}

func (g *intro) Update() error {
	g.tick++
	if g.mode == credits {
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.mode = menu
		}
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		switch g.currentSelection {
		case 0:
			g.state.QueueAction(state.NewGame)
		case 1:
			g.mode = credits
			return nil
		case 2:
			g.state.QueueAction(state.Quit)
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
		if g.currentSelection > 0 {
			g.currentSelection--
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) {
		if g.currentSelection < len(g.menuOptions)-1 {
			g.currentSelection++
		}
	}
	return nil
}

func (g *intro) Draw(screen *ebiten.Image) {
	if g.mode == credits {
		assets.NeonText(screen, "Credits", g.face, 100, 100, 2, assets.Pink)
		assets.NeonText(screen, "perbu", g.face, 100, 200, 2, assets.Cyan)
		return
	}
	// The font is monospaced and as wide as it is tall, so centring is simple.
	centre := func(s string, size int) int { return g.state.GetWidth()/2 - len(s)*size/2 }
	assets.NeonText(screen, "EXTRATERRESTRIAL", g.titleFace, centre("EXTRATERRESTRIAL", titleSize), 220, 3, assets.Pink)
	assets.NeonText(screen, "TRESPASSERS", g.titleFace, centre("TRESPASSERS", titleSize), 300, 3, assets.Pink)
	for i, option := range g.menuOptions {
		x, y := centre(option, optionSize), 460+i*60
		if i == g.currentSelection {
			// The selected option breathes.
			pulse := 0.8 + 0.2*math.Sin(float64(g.tick)/9)
			assets.NeonText(screen, option, g.face, x, y, 2, assets.Dim(assets.Cyan, pulse))
		} else {
			text.Draw(screen, option, g.face, x, y, assets.Dim(assets.Violet, 0.55))
		}
	}
}

const (
	titleSize  = 48
	optionSize = 24
)

func (g *intro) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.state.GetDimensions()
}
