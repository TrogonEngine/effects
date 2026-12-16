# Trogon Effects

Sample CPU particles into a Trogon frame packet. Each particle follows the simulation clock, so a paused viewport and a replay produce the same billboards. Sampling works without a GPU.

```go
import (
    "github.com/trogonengine/core/contracts/gfx"
    "github.com/trogonengine/effects"
)

func appendSteam(frame *gfx.FramePacket, tick uint64, alpha float32) {
    steam := effects.Emitter{
        ID: 8, Count: 32, Lifetime: 120,
        Velocity: [3]float32{0, 2, 0}, Jitter: [3]float32{.1, 0, .1},
        Start: [2]float32{.05, .05}, End: [2]float32{.4, .4},
        Color: [4]float32{1, 1, 1, .25},
    }
    steam.Append(frame, tick, alpha)
}
```

Append after scene extraction and before frame publication. Use a stable ID per emitter. Lifetime and tick use a 60 Hz clock. Alpha is the fractional tick in `[0, 1)`. Start and End specify billboard half-sizes.

## Build an effect

An [`Effect`](effect.go) groups sources with birth shapes, bursts, drag, wind, a bouncing floor and curves over life. `New` validates it against a particle budget. `Append` finds the particles alive at any tick directly, so seeking costs the same as playing.

```go
sparks, _ := effects.Preset("sparks")
sys, err := effects.New(sparks)
// Each frame, for as long as the effect lasts:
sys.Append(frame, effects.Play{ID: 100, Start: hitTick, Pose: effects.Pose{Position: hit}}, tick, alpha)
```

- `effects.Presets()` lists steam, smoke, fire, sparks, dust, splash, rain and snow. Change the returned `Effect` before `New` to adapt one.
- `Play.Follow` moves the effect. Particles keep the pose of their birth unless the source is `Local`. `Play.Stop` ends emission and lets live particles finish.
- `Bounds` gives a box for culling and `Peak` the capacity to reserve. With that capacity `Append` does not allocate.
- `Load` and `Save` use JSON and refuse unknown fields.

The renderer draws particles as soft discs that face the camera. It has no textures, flipbooks, spin, velocity stretching or depth fade for them yet.

Run `GOWORK=off go test ./...` to verify the [executable example and replay tests](emitter_test.go).

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them. Use the exact version selected in the SDK's go.mod to reproduce a game build.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
