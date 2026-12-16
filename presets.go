package effects

import (
	"fmt"
	"math"

	"github.com/go-gl/mathgl/mgl32"
)

// Presets lists the names that Preset knows.
func Presets() []string {
	return []string{"steam", "smoke", "fire", "sparks", "dust", "splash", "rain", "snow"}
}

// Preset returns a ready-made effect to play as it is or to change first.
// Sparks, dust and splash play once and the others loop. Sparks and splash
// land on a floor at height zero in world space; rain and snow cover a 10 m
// square and fall from 6 m above the pose.
func Preset(name string) (Effect, error) {
	down := mgl32.Vec3{0, -9.81, 0}
	up := mgl32.Vec3{0, 1, 0}
	fade := []ColorKey{
		{At: 0, Color: mgl32.Vec4{1, 1, 1, 0}, Smooth: true},
		{At: .2, Color: mgl32.Vec4{1, 1, 1, 1}},
		{At: 1, Color: mgl32.Vec4{1, 1, 1, 0}},
	}
	var sources []Source
	switch name {
	case "steam":
		sources = []Source{{
			Name: "steam", Count: 24, Duration: 60, Prewarm: 120, Lifetime: 90,
			Shape: Shape{Kind: Disc, Radius: .08}, Direction: up, Spread: .2, Speed: 1.8, Drag: .8,
			Wobble: Wobble{Amplitude: mgl32.Vec3{.05, 0, .05}, Frequency: .5},
			Size:   mgl32.Vec2{.4, .4}, SizeOver: []SizeKey{{At: 0, Scale: .15}, {At: 1, Scale: 1}},
			Color: mgl32.Vec4{1, 1, 1, .25}, ColorOver: fade,
			Vary: Vary{Lifetime: .2, Speed: .3, Size: .3},
		}}
	case "smoke":
		sources = []Source{{
			Name: "smoke", Count: 12, Duration: 60, Prewarm: 240, Lifetime: 210,
			Shape: Shape{Kind: Disc, Radius: .2}, Direction: up, Spread: .25, Speed: 1.2,
			Drag: .5, Wind: mgl32.Vec3{.3, .4, 0},
			Wobble: Wobble{Amplitude: mgl32.Vec3{.12, .05, .12}, Frequency: .25},
			Size:   mgl32.Vec2{1, 1}, SizeOver: []SizeKey{{At: 0, Scale: .2}, {At: 1, Scale: 1}},
			Color: mgl32.Vec4{.12, .12, .13, .45}, ColorOver: fade,
			Vary: Vary{Lifetime: .25, Speed: .3, Size: .3, Brightness: .25},
		}}
	case "fire":
		sources = []Source{{
			Name: "flame", Count: 40, Duration: 60, Prewarm: 60, Lifetime: 42,
			Shape: Shape{Kind: Disc, Radius: .2}, Direction: up, Spread: .15, Speed: 1.6,
			Wobble: Wobble{Amplitude: mgl32.Vec3{.04, 0, .04}, Frequency: 1.5},
			Size:   mgl32.Vec2{.18, .24}, SizeOver: []SizeKey{{At: 0, Scale: .6, Smooth: true}, {At: .25, Scale: 1}, {At: 1, Scale: .1}},
			Color: mgl32.Vec4{6, 2.6, .7, .6}, ColorOver: []ColorKey{
				{At: 0, Color: mgl32.Vec4{1, 1, 1, 0}}, {At: .1, Color: mgl32.Vec4{1, 1, 1, 1}},
				{At: 1, Color: mgl32.Vec4{.4, .1, .05, 0}},
			},
			Vary: Vary{Lifetime: .3, Speed: .3, Size: .3, Brightness: .2},
		}, {
			Name: "smoke", Count: 8, Duration: 60, Prewarm: 120, Lifetime: 110,
			Offset: mgl32.Vec3{0, .8, 0}, Shape: Shape{Kind: Disc, Radius: .12},
			Direction: up, Spread: .25, Speed: 1.2, Drag: .4,
			Size: mgl32.Vec2{.55, .55}, SizeOver: []SizeKey{{At: 0, Scale: .3}, {At: 1, Scale: 1}},
			Color: mgl32.Vec4{.08, .08, .08, .3}, ColorOver: fade,
			Vary: Vary{Lifetime: .2, Speed: .3, Size: .3},
		}}
	case "sparks":
		sources = []Source{{
			Name: "sparks", Bursts: []Burst{{Count: 48}}, Duration: 1, Loops: 1, Lifetime: 60,
			Direction: up, Spread: 1.2, Speed: 4, Acceleration: down,
			Floor: &Floor{Bounce: .4, Friction: .3},
			Size:  mgl32.Vec2{.018, .018},
			Color: mgl32.Vec4{12, 6, 1.6, 1}, ColorOver: []ColorKey{
				{At: 0, Color: mgl32.Vec4{1, 1, 1, 1}}, {At: .6, Color: mgl32.Vec4{.6, .3, .15, 1}},
				{At: 1, Color: mgl32.Vec4{.2, .05, .02, 0}},
			},
			Vary: Vary{Lifetime: .4, Speed: .5, Size: .3},
		}}
	case "dust":
		sources = []Source{{
			Name: "dust", Bursts: []Burst{{Count: 20}}, Duration: 1, Loops: 1, Lifetime: 70,
			Shape: Shape{Kind: Cone, Radius: .15, Hollow: .6, Angle: 1.45}, Speed: 1.6, Drag: 4,
			Size: mgl32.Vec2{.3, .3}, SizeOver: []SizeKey{{At: 0, Scale: .3}, {At: .3, Scale: .8}, {At: 1, Scale: 1}},
			Color: mgl32.Vec4{.45, .4, .33, .3}, ColorOver: fade,
			Vary: Vary{Lifetime: .3, Speed: .4, Size: .3, Brightness: .1},
		}}
	case "splash":
		sources = []Source{{
			Name: "drops", Bursts: []Burst{{Count: 40}}, Duration: 1, Loops: 1, Lifetime: 60,
			Shape: Shape{Kind: Cone, Radius: .1, Hollow: .5, Angle: .6}, Speed: 3, Acceleration: down,
			Floor: &Floor{Kill: true}, Size: mgl32.Vec2{.025, .025},
			Color: mgl32.Vec4{.65, .85, 1, .7}, Vary: Vary{Speed: .4, Size: .4},
		}, {
			Name: "mist", Bursts: []Burst{{Count: 8}}, Duration: 1, Loops: 1, Lifetime: 40,
			Shape: Shape{Kind: Disc, Radius: .1}, Direction: up, Spread: .6, Speed: 1, Drag: 3,
			Size: mgl32.Vec2{.25, .25}, SizeOver: []SizeKey{{At: 0, Scale: .3}, {At: 1, Scale: 1}},
			Color: mgl32.Vec4{.8, .9, 1, .2}, ColorOver: fade, Vary: Vary{Lifetime: .2, Speed: .3, Size: .2},
		}}
	case "rain":
		sources = []Source{{
			Name: "rain", Count: 600, Duration: 60, Prewarm: 60, Lifetime: 45,
			Offset: mgl32.Vec3{0, 6, 0}, Shape: Shape{Kind: Box, Half: mgl32.Vec3{5, 0, 5}},
			Direction: mgl32.Vec3{0, -1, 0}, Speed: 8,
			Size: mgl32.Vec2{.006, .09}, Color: mgl32.Vec4{.7, .8, 1, .35},
			Vary: Vary{Speed: .1, Size: .3},
		}}
	case "snow":
		sources = []Source{{
			Name: "snow", Count: 90, Duration: 60, Prewarm: 480, Lifetime: 400,
			Offset: mgl32.Vec3{0, 6, 0}, Shape: Shape{Kind: Box, Half: mgl32.Vec3{5, 0, 5}},
			Direction: mgl32.Vec3{0, -1, 0}, Spread: math.Pi / 12, Speed: .9,
			Wobble: Wobble{Amplitude: mgl32.Vec3{.12, 0, .12}, Frequency: .3},
			Size:   mgl32.Vec2{.02, .02}, Color: mgl32.Vec4{1, 1, 1, .8}, ColorOver: []ColorKey{
				{At: 0, Color: mgl32.Vec4{1, 1, 1, 0}}, {At: .1, Color: mgl32.Vec4{1, 1, 1, 1}},
				{At: .9, Color: mgl32.Vec4{1, 1, 1, 1}}, {At: 1, Color: mgl32.Vec4{1, 1, 1, 0}},
			},
			Vary: Vary{Speed: .3, Size: .4},
		}}
	default:
		return Effect{}, fmt.Errorf("effects: unknown preset %q", name)
	}
	return Effect{Name: name, Sources: sources}, nil
}
