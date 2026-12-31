package game

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/perbu/extraterrestrial_trespassers/assets"
	"github.com/perbu/extraterrestrial_trespassers/shader"
	"github.com/perbu/extraterrestrial_trespassers/state"
	"math/rand"
	"time"
)

type Game struct {
	player      player
	alienFleet  *fleet
	projectiles []*projectile
	bombs       []*bomb
	lives       *lives
	state       *state.Global
	sparks      []spark
	rings       []blastRing
	neon        *shader.Neon
	score       *score
}

type position struct {
	x int
	y int
}

func NewGame(audio *audio.Context, global *state.Global, neon *shader.Neon) *Game {
	g := &Game{neon: neon}
	g.lives = NewLife(24, 16, g)
	g.alienFleet = g.newFleet(global, audio, 1)
	g.bombs = make([]*bomb, 0, 10)
	g.state = global
	g.player = newPlayer(audio, global, g)
	g.score = g.newScore()
	return g
}

func (g *Game) Update() error {
	if g.player.dead {
		if g.lives.GetLives() < 0 {
			g.state.QueueAction(state.GameOver)
			return nil
		}
		g.player.Respawn()
		// freeze the game for 2 seconds
		g.state.FreezeUntil(time.Now().Add(2 * time.Second))
		g.player.dead = false
	}

	g.player.Update()
	for _, p := range g.projectiles {
		p.Update()
		// A wake of pixels that hangs in the air, sliding around the colour wheel.
		p.hue += 0.5 * tickTime
		g.trail(float64(p.position.x)+2.5, float64(p.position.y)+2.5, float64(-p.speed),
			hue(p.hue+between(-0.04, 0.04), 0.7), 1+p.speed/6, 1.0)
	}
	g.alienFleet.Update()
	g.projectiles = filterProjectiles(g.projectiles)
	g.UpdateEffects()

	// Check for collisions between projectiles and enemies
	for _, e := range g.alienFleet.enemies {
		for _, p := range g.projectiles {
			if collides(e.asset, e.position, p.asset, p.position) {
				// remove the projectile from the screen
				p.position.y = -10
				e.kill(p)
			}
		}
	}
	// remove dead enemies from the fleet
	g.alienFleet.enemies = filterEnemies(g.alienFleet.enemies)

	for _, b := range g.bombs {
		b.Update()
		if rand.Intn(2) == 0 {
			g.trail(float64(b.position.x)+3.5, float64(b.position.y)+3.5, float64(b.speed),
				fromColor(assets.Orange).shifted(between(-0.06, 0.04)), 1, 0.5)
		}
	}
	g.bombs = filterBombs(g.bombs, g.state.GetHeight())

	// Check for collisions between bombs and player
	for _, b := range g.bombs {
		if collides(b.asset, b.position, g.player.asset, g.player.position) {
			fmt.Println("player hit by bomb")
			g.player.Collision()
			b.position.y = -10

		}
	}
	// check for collisions between bombs and projectiles
	for _, b := range g.bombs {
		for _, p := range g.projectiles {
			if collides(b.asset, b.position, p.asset, p.position) {
				g.burst(float64(b.position.x), float64(b.position.y), fromColor(assets.Orange), 14, 220, 0.4)
				b.position.y = -10
				p.position.y = -10
			}
		}
	}
	// check for collisions between player and enemies:
	for _, e := range g.alienFleet.enemies {
		if collides(e.asset, e.position, g.player.asset, g.player.position) {
			fmt.Println("player hit by enemy")
			g.player.Collision()
			e.dead = true
		}
	}
	return nil
}

func filterEnemies(enemies []*enemy) []*enemy {
	var filtered []*enemy
	for _, e := range enemies {
		if !e.dead {
			filtered = append(filtered, e)
		}
	}
	return filtered
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.player.Draw(screen)
	for _, p := range g.projectiles {
		drawGlow(screen, float64(p.position.x)+2.5, float64(p.position.y)+2.5, 16, hue(p.hue, 0.7), 0.7)
		p.Draw(screen)
	}
	g.alienFleet.Draw(screen)
	for _, b := range g.bombs {
		drawGlow(screen, float64(b.position.x)+3.5, float64(b.position.y)+3.5, 20, fromColor(assets.Orange), 0.8)
		b.Draw(screen)
	}
	g.drawEffects(screen)
	g.score.Draw(screen)
	g.lives.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.state.GetDimensions()
}

func removeElement[T any](s []T, index int) []T {
	if index < 0 || index >= len(s) {
		// If the index is out of range, return the original slice
		return s
	}
	return append(s[:index], s[index+1:]...)
}
