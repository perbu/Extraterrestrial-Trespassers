package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/perbu/extraterrestrial_trespassers/assets"
	"github.com/perbu/extraterrestrial_trespassers/state"
	"math"
	"math/rand"
	"time"
)

type player struct {
	position    position
	asset       assets.Asset
	shootPlayer *audio.Player
	crashPlayer *audio.Player
	global      *state.Global
	game        *Game
	dead        bool
	gun         *gun
	demoTick    int
}

func newPlayer(aud *audio.Context, state *state.Global, game *Game) player {
	shootPlayer, _ := aud.NewPlayer(assets.GetShootSound())
	crashPlayer, _ := aud.NewPlayer(assets.GetThud())
	p := player{
		position: position{
			x: state.GetWidth() / 2,
			y: state.GetHeight() - 60,
		},
		asset:       assets.GetPlayer(),
		shootPlayer: shootPlayer,
		crashPlayer: crashPlayer,
		global:      state,
		game:        game,
	}
	p.gun = p.newGun() // attach a gun.
	return p
}

func (p *player) Update() {
	if ebiten.IsKeyPressed(ebiten.KeyLeft) {
		if p.position.x > 0 {
			p.position.x -= 5
		}
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight) {
		if p.position.x < p.global.GetWidth()-p.asset.Bounds.Dx() {
			p.position.x += 5
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		p.Shoot()
	}
	if p.global.IsDemo() {
		p.demo()
	}
	// The engines idle in a slow drift of dust.
	if rand.Intn(3) != 0 {
		b := p.asset.Bounds
		p.game.emitSpark(
			float64(p.position.x)+between(8, float64(b.Dx())-8), float64(p.position.y+b.Dy()),
			math.Pi/2+between(-0.5, 0.5), between(25, 110),
			fromColor(assets.Orange).shifted(between(-0.05, 0.08)), between(0.4, 1.1), 0.5, between(0.45, 0.95))
	}

}
func (p *player) Draw(screen *ebiten.Image) {
	p.gun.Draw(screen)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(p.position.x), float64(p.position.y))

	if p.global.IsFrozen() {
		if time.Now().UnixMilli()/100%2 == 0 {
			return
		}
	}
	screen.DrawImage(p.asset.Sprite, op)

}

func (p *player) Shoot() {
	vol := p.game.state.GetVolume()
	p.shootPlayer.SetVolume(vol)
	_ = p.shootPlayer.Rewind()
	p.shootPlayer.Play()
	gunpos := p.getGunPlacement()
	proj := &projectile{
		asset:    assets.GetProjectile(),
		position: gunpos,
		speed:    p.gun.fire(),
		hue:      0.51,
	}
	p.game.burst(float64(gunpos.x)+2.5, float64(gunpos.y), fromColor(assets.Cyan), 6, 160, 0.3)
	p.game.projectiles = append(p.game.projectiles, proj)
}

func (p *player) getGunPlacement() position {
	return position{
		x: p.position.x + p.asset.Bounds.Max.X/2,
		y: p.position.y,
	}
}

func (p *player) Collision() {
	vol := p.game.state.GetVolume()
	p.crashPlayer.SetVolume(vol)
	_ = p.crashPlayer.Rewind()
	p.crashPlayer.Play()
	p.game.lives.DecrementLives()
	b := p.asset.Bounds
	x, y := float64(p.position.x+b.Dx()/2), float64(p.position.y+b.Dy()/2)
	cyan := fromColor(assets.Cyan)
	p.game.burst(x, y, cyan, 160, 620, 1.0)
	p.game.ring(x, y, 110, cyan.hot(0.5))
	p.game.neon.Shock(x, y, 1)
	p.game.neon.Shake(14)
	p.global.FreezeUntil(time.Now().Add(2 * time.Second))
	p.dead = true

}

func (p *player) Respawn() {
	centerX := p.global.GetWidth() / 2
	p.position.x = centerX
	rect := p.asset.Bounds
	// leave one whole player on each side of the center
	xMin := centerX - rect.Max.X
	xMax := centerX + rect.Max.X
	yMin := 300
	// now clear the bombs that are 200 pixels above the player
	for i, bomb := range p.game.bombs {
		if bomb.position.x > xMin && bomb.position.x < xMax && bomb.position.y > yMin {
			removeElement(p.game.bombs, i)
		}
	}
}

// demo flies the ship by itself: it sweeps the screen and fires at a steady rate.
func (p *player) demo() {
	p.demoTick++
	span := float64(p.global.GetWidth() - 2*p.global.GetMargins())
	p.position.x = p.global.GetMargins() + int(span*(0.5+0.5*math.Sin(float64(p.demoTick)/70)))
	if p.demoTick%18 == 0 {
		p.Shoot()
	}
}
