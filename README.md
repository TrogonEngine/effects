# Trogon Effects

Sample CPU particles into a Trogon frame packet. Each particle follows the simulation clock, so a paused viewport and a replay produce the same billboards. Sampling works without a GPU.

## Emit rising steam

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

- `Tick` and `Lifetime` count 60 Hz ticks. `Alpha` is the fractional tick in `[0, 1)`. The example samples a continuous emitter at tick 60½. Each particle repeats every 120 ticks.
- `Velocity` and `Jitter` use world units per second. `Acceleration` uses world units per second squared. A stable `ID` keeps the same starting spread, velocity jitter and age offsets when seeking or replaying.
- `Start` and `End` are half-width and half-height in world units. They interpolate linearly. Opacity peaks at `Color[3]` halfway through a particle's lifetime and fades to zero at the ends.
- A zero `Lifetime` or nonpositive `Count` leaves the packet unchanged.

## Test

Run the [executable example and replay tests](emitter_test.go) from this repository with Go 1.27.1.

```sh
GOWORK=off CGO_ENABLED=0 go test ./...
```

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them. Use the exact version selected in the SDK's go.mod to reproduce a game build.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
