package game

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/perbu/extraterrestrial_trespassers/assets"
	"golang.org/x/image/font"
)

type score struct {
	score    int
	position position
	face     font.Face
	game     *Game
}

func (g *Game) newScore() *score {
	face, err := assets.GetFont(16)
	if err != nil {
		panic(err)
	}
	g.state.GetWidth()
	return &score{
		position: position{
			g.state.GetWidth() - 300,
			30,
		},
		face: face,
		game: g,
	}
}

func (s *score) AddScore(amount int) {
	s.score += amount
}

func (s *score) Draw(screen *ebiten.Image) {
	mess := fmt.Sprintf("Level %d Score: %d", s.game.alienFleet.level, s.score)
	assets.NeonText(screen, mess, s.face, s.position.x, s.position.y, 1, assets.Ice)
}
