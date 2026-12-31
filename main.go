package main

import (
	_ "embed"
	"errors"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/joho/godotenv"
	"github.com/perbu/extraterrestrial_trespassers/assets"
	"github.com/perbu/extraterrestrial_trespassers/game"
	"github.com/perbu/extraterrestrial_trespassers/intro"
	"github.com/perbu/extraterrestrial_trespassers/shader"
	"github.com/perbu/extraterrestrial_trespassers/state"
	"image"
	"image/png"
	"log"
	"os"
)

type App struct {
	game         *game.Game
	intro        *intro.StarField
	state        *state.Global
	song         *audio.Player
	music        bool
	audioContext *audio.Context
	shaderBuffer *ebiten.Image
	neon         *shader.Neon
	snapshot     string // dev: write a frame to this file and quit
	tick         int
}

func main() {
	_ = godotenv.Load()

	s := state.Initial()
	ebiten.SetWindowSize(s.GetDimensions())
	ebiten.SetWindowTitle("Extraterrestrial Trespassers")
	snapshot := os.Getenv("SNAPSHOT")
	ebiten.SetFullscreen(snapshot == "")

	neon, err := shader.NewNeon(s.GetDimensions())
	if err != nil {
		panic(err)
	}

	acontext := audio.NewContext(44100)
	song, _ := acontext.NewPlayer(assets.GetSong())
	app := &App{
		audioContext: acontext,
		game:         game.NewGame(acontext, s, neon),
		intro:        intro.NewStarField(s),
		state:        s,
		song:         song,
		music:        musicEnabled(),
		shaderBuffer: ebiten.NewImage(s.GetDimensions()),
		neon:         neon,
		snapshot:     snapshot,
	}
	if s.IsDemo() {
		s.SetScene(state.SceneGame)
	}
	err = ebiten.RunGame(app)
	if err != nil {
		log.Fatal(err)
	}
}

func (a *App) Update() error {
	if a.music && !a.song.IsPlaying() {
		_ = a.song.Rewind()
		a.song.Play()
	}
	a.tick++
	a.neon.Update()
	// is global state update returns true, we should abort the update,
	// since we are in a transition state. The sparks keep flying though.
	if a.state.Update() {
		if a.state.GetScene() == state.SceneGame {
			a.game.UpdateEffects()
		}
		return nil
	}

	switch a.state.GetScene() {
	case state.SceneMenu:
		a.song.SetVolume(1.0)
		action := a.state.ShiftAction()
		switch action {
		case state.Nothing:
			break
		case state.NewGame:
			a.state.SetScene(state.SceneGame)
			a.game = game.NewGame(a.audioContext, a.state, a.neon)
		case state.ShowCredits:
			a.state.SetScene(state.SceneCredits)
		case state.Quit:
			return errors.New("quit")
		case state.GameOver:
			a.state.SetScene(state.SceneMenu)
		default:
			fmt.Println("unhandled action:", action.String())
		}
		return a.intro.Update()
	case state.SceneGame:
		a.song.SetVolume(0.5)
		action := a.state.ShiftAction()
		switch action {
		case state.Nothing:
			break
		case state.GameOver:
			a.state.SetScene(state.SceneMenu)
		case state.Quit:
			return errors.New("quit")
		default:
			panic("unhandled default case")
		}
		return a.game.Update()
	case state.SceneCredits:
		panic("not implemented")
	}
	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	a.neon.DrawBackdrop(a.shaderBuffer)
	switch a.state.GetScene() {
	case state.SceneMenu:
		a.intro.Draw(a.shaderBuffer)
	case state.SceneGame:
		a.game.Draw(a.shaderBuffer)
	case state.SceneCredits:
		panic("not implemented")
	}
	err := a.neon.Apply(screen, a.shaderBuffer)
	if err != nil {
		panic(err)
	}
	if a.snapshot != "" && a.tick >= snapshotTick {
		a.saveSnapshot()
	}
}

const snapshotTick = 300

// saveSnapshot renders the current frame to the SNAPSHOT file and exits.
func (a *App) saveSnapshot() {
	w, h := a.state.GetDimensions()
	out := ebiten.NewImage(w, h)
	_ = a.neon.Apply(out, a.shaderBuffer)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	out.ReadPixels(img.Pix)
	f, err := os.Create(a.snapshot)
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	_ = f.Close()
	os.Exit(0)
}

func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	return a.state.GetDimensions()
}

func musicEnabled() bool {
	_, ok := os.LookupEnv("MUSIC_DISABLED")
	fmt.Println("music enabled:", !ok)
	return !ok
}
