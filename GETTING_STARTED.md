# Trogon Effects

Particle effects for 3D and 2D, computed on the CPU. They follow the simulation clock, so a paused game and a replay show the same particles.

[Documentation](https://trogonengine.github.io/docs/effects/) · [All modules](https://trogonengine.github.io/docs/#modules) · [Changelog](CHANGELOG.md)

## Install

```sh
go get github.com/trogonengine/effects@latest
```

Needs Go 1.27 or later.

## Emit rising steam

An `Emitter` adds its particles to a frame packet. It needs no GPU.

```go
package main

import (
	"fmt"

	"github.com/trogonengine/core/contracts/gfx"
	"github.com/trogonengine/effects"
)

func main() {
	steam := effects.Emitter{
		ID: 8, Count: 32, Lifetime: 120,
		Velocity: [3]float32{0, 2, 0}, Jitter: [3]float32{.1, 0, .1},
		Start: [2]float32{.05, .05}, End: [2]float32{.4, .4},
		Color: [4]float32{1, 1, 1, .25},
	}
	frame := gfx.FramePacket{Tick: 60, Alpha: .5}
	steam.Append(&frame, frame.Tick, frame.Alpha)
	fmt.Println(len(frame.Billboards)) // 32
}
```

## Sample each frame

Call [`Emitter.Append`](emitter.go) after scene extraction and before frame publication. It adds `Count` billboards to the packet, preserving earlier emitters. When reusing a packet, call `frame.Reset()` **before** extracting the next scene. This clears all frame data and keeps the slice capacity.

- `Tick` and `Lifetime` count 60 Hz ticks. `Alpha` is the fractional tick in `[0, 1)`. The example samples a continuous emitter at tick 60.5. Each particle repeats every 120 ticks.
- `Velocity` and `Jitter` use world units per second. `Acceleration` uses world units per second squared. A stable `ID` keeps the same starting spread, velocity jitter and age offsets when seeking or replaying.
- `Start` and `End` are half-width and half-height in world units. They interpolate linearly. Opacity peaks at `Color[3]` halfway through a particle's lifetime and fades to zero at the ends.
- A zero `Lifetime` or nonpositive `Count` leaves the packet unchanged.

## Build an effect

An [`Effect`](effect.go) groups sources with birth shapes, bursts, drag, wind, a bouncing floor and curves over life. `New` validates it against a particle budget. `Append` finds the particles alive at any tick directly, so seeking costs the same as playing.

```go
sparks, _ := effects.Preset("sparks")
sys, err := effects.New(sparks)
// Each frame, for as long as the effect lasts:
sys.Append(frame, effects.Play{ID: 100, Start: hitTick, Pose: effects.Pose{Position: hit}}, tick, alpha)
```

- `effects.Presets()` lists the 16 ready-made kinds, from steam and fire to explosion, lightning and portal. `Generate` varies them.
- `Play.Follow` moves the effect. Particles keep the pose of their birth unless the source is `Local`. `Play.Stop` ends emission and lets live particles finish.
- `Play.ID` is the first emitter ID. Reserve `sys.Sources()` consecutive IDs for each play.
- `Bounds` gives a box for a fixed pose. If `Play.Follow` moves the effect, combine the boxes for the poses over the longest particle lifetime. Account for any changes from `Play.Modify` yourself.
- To avoid growing the frame slices, leave room for `sys.Peak()` more billboards, up to `sys.Sources()` new entries in `frame.Looks` and up to `len(sparks.Glows)` new lights.
- `Load` and `Save` use JSON and refuse unknown fields.

## Generate effects for 3D and 2D

[`Generate`](generate.go) makes an effect from a short recipe. The same recipe always gives the same effect, and a new seed gives a new variation.

```go
e, err := effects.Generate(effects.Recipe{
    Kind: "explosion", Seed: 7, Size: 2,
    Colors: []mgl32.Vec3{{.2, .4, 1}},
})
flat, err := effects.Generate(effects.Recipe{Kind: "fire", Flat: true}) // for a 2D scene
```

The command writes the same thing as JSON for `Load`:

```sh
go run ./cmd/effectgen -kind explosion -2d -seed 7 -set sources.sparks.speed=12 -o boom.json
```

## Light and shaders

A source's [`Look`](look.go) says how much of the scene's light its particles take, how much passes through them and whether they are round. [`Glow`](glow.go) does the reverse: it is a light the effect casts on the scene. Both work in 3D and in the renderer's [2D scene](https://github.com/TrogonEngine/render/tree/main/scene2d).

Give the renderer an effect's shaders before its first frame. Without them the particles are soft discs.

```go
err := sys.AddShaders(renderer, pass2D) // either or both
```

To draw particles your own way, write one WGSL function and put it in the effect's `Shaders`. The same text runs in 3D and in 2D, and the renderer adds the light.

```wgsl
fn surface(p: Particle) -> Surface {
    let ring = 1.0 - smoothstep(0.0, 0.1, abs(length(p.uv) - p.age));
    return painted(vec4<f32>(p.color.rgb, p.color.a * ring));
}
```

[particle.wgsl](https://github.com/TrogonEngine/render/blob/main/shaders/particle.wgsl) lists what a shader can read, return and call. `StockShader` returns the text of the nine that come with the module, to start from.

## Change anything

- An `Effect` is plain data: change any field, or use `Set` with a path such as `"sources.flame.look.light"`. `Fields` lists every number with its range, for an inspector.
- `Spin`, `Swirl`, `Stretch` and `Facing` turn particles, carry them around an axis, stretch them along their path and lay them on the ground.
- `Play.Modify` is called for each particle, to move, recolour or hide it from Go. Keep it a pure function, so that pauses and replays still match.

Particles have no image textures or flipbooks. In 3D they do not fade where they meet a surface, so large smoke shows a line on the ground.

## Test

```sh
GOWORK=off go test ./...
```

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://github.com/TrogonEngine/trogon) tests updates before it adopts them. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md).

No license has been chosen for this module yet.
