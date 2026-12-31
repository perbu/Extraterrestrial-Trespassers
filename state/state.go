package state

import (
	"os"
	"strconv"
	"time"
)

type Global struct {
	width       int
	height      int
	margins     int
	scene       Scene
	actions     []Action // queue of actions to be processed
	freezeUntil time.Time
	volume      float64
	demo        bool
}

type Scene int

const (
	SceneMenu Scene = iota
	SceneGame
	SceneCredits
)

type Action int

// These are the global actions that can be queued. They're all affecting the global state of the game.
// Other events are handled locally.
const (
	Nothing Action = iota
	Quit
	NewGame
	ShowCredits
	GameOver
)

// make strings:
//go:generate stringer -type=Action

func Initial() *Global {
	volStr := os.Getenv("VOLUME")
	vol := 0.8
	if volStr != "" {
		var err error
		// read the volume float from env:
		vol, err = strconv.ParseFloat(volStr, 64)
		if err != nil {
			vol = 0.8
		}
	}

	return &Global{
		width:   1200,
		height:  900,
		margins: 50,
		scene:   SceneMenu,
		volume:  vol,
		demo:    os.Getenv("DEMO") != "",
	}
}

func (g *Global) Update() bool {
	// don't update the game if we are frozen
	return g.IsFrozen()
}

func (g *Global) QueueAction(action Action) {
	g.actions = append(g.actions, action)
}

func (g *Global) ShiftAction() Action {
	if len(g.actions) == 0 {
		return Nothing
	}
	action := g.actions[0]
	g.actions = g.actions[1:]
	return action
}

func (g *Global) SetScene(scene Scene) {
	g.scene = scene
}

func (g *Global) GetScene() Scene {
	return g.scene
}

func (g *Global) GetDimensions() (int, int) {
	return g.width, g.height
}

func (g *Global) GetWidth() int {
	return g.width
}

func (g *Global) GetHeight() int {
	return g.height
}

func (g *Global) GetMargins() int {
	return g.margins
}

func (g *Global) FreezeUntil(t time.Time) {
	g.freezeUntil = t
}

func (g *Global) IsFrozen() bool {
	return g.freezeUntil.After(time.Now())
}

func (g *Global) GetVolume() float64 {
	return g.volume
}

// IsDemo reports whether the game plays itself (DEMO is set). Used to look at the visuals.
func (g *Global) IsDemo() bool {
	return g.demo
}
