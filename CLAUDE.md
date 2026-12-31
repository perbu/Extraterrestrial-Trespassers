# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build and Run Commands

```bash
# Run the game
go run .

# Run tests
go test ./...

# Run a specific test
go test ./game -run TestCollides

# Generate stringer (if you modify state/Action)
go generate ./state
```

## Environment Variables

- `MUSIC_DISABLED` - Set to any value to disable background music
- `VOLUME` - Float between 0.0-1.0 (default: 0.8)
- Supports `.env` file via godotenv
- `DEMO` - Dev: skip the menu and let the ship fly and fire by itself
- `SNAPSHOT` - Dev: run windowed, write a PNG of the frame after 5 seconds to this path, and quit

## Architecture

This is a Space Invaders-style game built with [Ebiten](https://ebiten.org/) (2D game library for Go).

### Package Structure

- **main.go** - Application entry point and game loop orchestration via `App` struct. Manages scene transitions and shader rendering pipeline.
- **state/** - Global game state including scene management (Menu, Game, Credits) and action queue for cross-component communication. Actions are queued and shifted to handle state transitions.
- **game/** - Core gameplay: player, alien fleet, projectiles, bombs, particles, collisions, scoring, lives. The `Game` struct owns all gameplay entities.
- **intro/** - Menu system with star field background animation.
- **assets/** - Embedded game assets (sprites, sounds, fonts) using Go's `//go:embed`. All assets are loaded at compile time.
- **shader/** - Post-processing. `Neon` (in use) draws the grid/starfield backdrop with shockwaves, adds a two-radius bloom, and finishes with chromatic aberration, scanlines and a vignette. The older CRT shaders (`crt_lotte.go`, `crt_basic.go`) are unused.

### Key Patterns

- **Scene-based architecture**: `state.Global` manages current scene; `App.Update()` dispatches to appropriate handler
- **Action queue**: Components communicate state changes (NewGame, GameOver, Quit) via `state.QueueAction()` / `state.ShiftAction()`
- **Freeze mechanism**: `state.FreezeUntil()` pauses game updates (used for respawn invincibility, level transitions)
- **Asset struct**: Wraps `ebiten.Image` with bounds for collision detection
- **Neon look**: sprites are repainted as neon tubes at load (`assets/neon.go`); sparks, trails and blast rings live in `game/spark.go` and are drawn additively so the bloom picks them up
- **Fleet behavior**: Aliens move horizontally, reverse and descend when hitting margins; speed increases as enemies die
