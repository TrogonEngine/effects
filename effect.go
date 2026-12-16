package effects

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"slices"

	"github.com/go-gl/mathgl/mgl32"
)

// DefaultBudget is the particle budget of an Effect that sets none.
const DefaultBudget = 4096

const (
	maxSources = 64
	maxTicks   = 1 << 20 // 4.8 hours: ages stay exact to a fraction of a tick.
	maxCount   = 1 << 20
	maxExtent  = 1e6 // Largest magnitude of an authored length, speed or colour.
	maxBounces = 16
)

// Effect is a named group of sources that play together. It is authored data:
// [New] validates it and [Load] reads it from JSON.
type Effect struct {
	Name string `json:"name"`
	// Budget caps the particles alive at once, summed over the sources.
	// New refuses an effect that can exceed it. Zero means DefaultBudget.
	Budget  int      `json:"budget,omitzero"`
	Sources []Source `json:"sources"`
}

// Source emits particles in cycles of Duration ticks at 60 Hz. Lengths are in
// metres, speeds in metres per second and angles in radians; +Y is up.
type Source struct {
	Name  string `json:"name"`
	Layer int32  `json:"layer,omitzero"`

	// Count particles leave at even intervals over each cycle, so a cycle
	// repeated without a Pause is a steady stream.
	Count    int     `json:"count,omitzero"`
	Bursts   []Burst `json:"bursts,omitempty"`
	Duration uint32  `json:"duration"`
	Pause    uint32  `json:"pause,omitzero"`
	// Loops is the number of cycles. Zero repeats until the Play stops.
	Loops uint32 `json:"loops,omitzero"`
	// Prewarm starts the source as if it had already run for this many ticks.
	Prewarm uint32 `json:"prewarm,omitzero"`
	// Local particles follow the moving pose. Others keep the pose of their
	// birth and move in world space.
	Local bool `json:"local,omitzero"`

	Offset mgl32.Vec3 `json:"offset,omitzero"`
	Shape  Shape      `json:"shape,omitzero"`
	// Direction is where particles leave to. Zero means outward from the Shape.
	Direction mgl32.Vec3 `json:"direction,omitzero"`
	// Spread is the half angle of the cone of directions around Direction.
	Spread float32 `json:"spread,omitzero"`
	Speed  float32 `json:"speed,omitzero"`

	Acceleration mgl32.Vec3 `json:"acceleration,omitzero"`
	// Drag pulls the velocity towards Wind at this rate per second.
	Drag   float32    `json:"drag,omitzero"`
	Wind   mgl32.Vec3 `json:"wind,omitzero"`
	Wobble Wobble     `json:"wobble,omitzero"`
	Floor  *Floor     `json:"floor,omitempty"`

	Lifetime uint32 `json:"lifetime"`
	// Size is the half-size of the billboard and Color its linear RGBA. The
	// curves multiply them over the particle's life; an empty curve is one.
	Size      mgl32.Vec2 `json:"size"`
	SizeOver  []SizeKey  `json:"size_over,omitempty"`
	Color     mgl32.Vec4 `json:"color"`
	ColorOver []ColorKey `json:"color_over,omitempty"`
	Vary      Vary       `json:"vary,omitzero"`
}

// Burst emits Count particles at once, At ticks into each cycle.
type Burst struct {
	At    uint32 `json:"at"`
	Count int    `json:"count"`
}

// Shape kinds. Particles are born uniformly over the shape's volume or area.
const (
	Point  = "point"
	Sphere = "sphere" // Radius; Hollow leaves out the inner part.
	Box    = "box"    // Half: one zero extent makes a rectangle, two a line.
	Disc   = "disc"   // Radius and Hollow, in the local XZ plane.
	// Cone is a Disc whose outward directions open from +Y at the centre to
	// Angle at the rim.
	Cone = "cone"
)

// Shape is where particles are born. An empty Kind is a Point.
type Shape struct {
	Kind   string     `json:"kind,omitzero"`
	Radius float32    `json:"radius,omitzero"`
	Half   mgl32.Vec3 `json:"half,omitzero"`
	// Hollow is the inner radius as a fraction of Radius; 1 is a thin shell.
	Hollow float32 `json:"hollow,omitzero"`
	Angle  float32 `json:"angle,omitzero"`
}

// Wobble sways each particle around its path, starting from no displacement.
// It moves at most twice Amplitude along each axis.
type Wobble struct {
	Amplitude mgl32.Vec3 `json:"amplitude,omitzero"`
	Frequency float32    `json:"frequency,omitzero"` // Cycles per second.
}

// Floor is a horizontal plane at Height, in world space or, for a Local
// source, in the pose's space. It needs a downward Acceleration without
// horizontal parts, and neither Drag nor Wobble.
type Floor struct {
	Height float32 `json:"height,omitzero"`
	// Kill removes a particle when it lands. Otherwise it bounces.
	Kill bool `json:"kill,omitzero"`
	// Bounce is the share of vertical speed kept by each bounce and Friction
	// the share of horizontal speed lost. A particle lies still once its
	// bounces end.
	Bounce   float32 `json:"bounce,omitzero"`
	Friction float32 `json:"friction,omitzero"`
}

// SizeKey is a size factor At a fraction of the particle's life.
type SizeKey struct {
	At    float32 `json:"at"`
	Scale float32 `json:"scale"`
	// Smooth eases from this key to the next instead of going straight.
	Smooth bool `json:"smooth,omitzero"`
}

// ColorKey is a colour factor At a fraction of the particle's life.
type ColorKey struct {
	At     float32    `json:"at"`
	Color  mgl32.Vec4 `json:"color"`
	Smooth bool       `json:"smooth,omitzero"`
}

// Vary randomises each particle by up to this fraction either way, in [0, 1).
type Vary struct {
	Lifetime   float32 `json:"lifetime,omitzero"`
	Speed      float32 `json:"speed,omitzero"`
	Size       float32 `json:"size,omitzero"`
	Brightness float32 `json:"brightness,omitzero"`
}

// Load reads one effect from JSON and checks it as [New] does. It refuses
// unknown and repeated fields and vectors of the wrong length.
func Load(data []byte) (Effect, error) {
	var e Effect
	if err := json.Unmarshal(data, &e, json.RejectUnknownMembers(true)); err != nil {
		return Effect{}, fmt.Errorf("effects: %w", err)
	}
	if err := e.Validate(); err != nil {
		return Effect{}, err
	}
	return e, nil
}

// Save writes a valid effect as indented JSON that Load reads back unchanged.
func (e Effect) Save() ([]byte, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err := json.MarshalWrite(&b, e, jsontext.WithIndent("  ")); err != nil {
		return nil, fmt.Errorf("effects: %w", err)
	}
	b.WriteByte('\n')
	return b.Bytes(), nil
}

// Validate reports the first field that New would refuse, with the names of
// the effect and the source.
func (e Effect) Validate() error {
	fail := func(format string, args ...any) error {
		return fmt.Errorf("effects: effect %q: %w", e.Name, fmt.Errorf(format, args...))
	}
	switch {
	case e.Name == "":
		return fail("name is empty")
	case e.Budget < 0 || e.Budget > maxCount:
		return fail("budget %d is outside 0 to %d", e.Budget, maxCount)
	case len(e.Sources) == 0 || len(e.Sources) > maxSources:
		return fail("has %d sources, want 1 to %d", len(e.Sources), maxSources)
	}
	peak := 0
	for i := range e.Sources {
		s := &e.Sources[i]
		if s.Name == "" {
			return fail("source %d: name is empty", i)
		}
		if slices.ContainsFunc(e.Sources[:i], func(o Source) bool { return o.Name == s.Name }) {
			return fail("source %q: name is used twice", s.Name)
		}
		if err := s.validate(); err != nil {
			return fail("source %q: %w", s.Name, err)
		}
		peak += s.peak()
	}
	if b := e.budget(); peak > b {
		return fail("up to %d particles live at once, over the budget of %d", peak, b)
	}
	return nil
}

func (e Effect) budget() int {
	if e.Budget == 0 {
		return DefaultBudget
	}
	return e.Budget
}

// within also refuses NaN, which fails every comparison.
func within(v, lo, hi float32) bool { return v >= lo && v <= hi }

func (s *Source) validate() error {
	type limit struct {
		name   string
		v      []float32
		lo, hi float32
	}
	for _, l := range []limit{
		{"offset", s.Offset[:], -maxExtent, maxExtent},
		{"shape.radius", []float32{s.Shape.Radius}, 0, maxExtent},
		{"shape.half", s.Shape.Half[:], 0, maxExtent},
		{"shape.hollow", []float32{s.Shape.Hollow}, 0, 1},
		{"shape.angle", []float32{s.Shape.Angle}, 0, math.Pi / 2},
		{"direction", s.Direction[:], -maxExtent, maxExtent},
		{"spread", []float32{s.Spread}, 0, math.Pi},
		{"speed", []float32{s.Speed}, 0, maxExtent},
		{"acceleration", s.Acceleration[:], -maxExtent, maxExtent},
		{"drag", []float32{s.Drag}, 0, 1000},
		{"wind", s.Wind[:], -maxExtent, maxExtent},
		{"wobble.amplitude", s.Wobble.Amplitude[:], 0, maxExtent},
		{"wobble.frequency", []float32{s.Wobble.Frequency}, 0, 30},
		{"size", s.Size[:], 0, maxExtent},
		{"color", s.Color[:3], 0, maxExtent},
		{"color alpha", s.Color[3:], 0, 1},
		{"vary.lifetime", []float32{s.Vary.Lifetime}, 0, .99},
		{"vary.speed", []float32{s.Vary.Speed}, 0, .99},
		{"vary.size", []float32{s.Vary.Size}, 0, .99},
		{"vary.brightness", []float32{s.Vary.Brightness}, 0, .99},
	} {
		for _, v := range l.v {
			if !within(v, l.lo, l.hi) {
				return fmt.Errorf("%s: %v is outside %v to %v", l.name, v, l.lo, l.hi)
			}
		}
	}
	for _, t := range []struct {
		name  string
		v, lo uint32
	}{{"duration", s.Duration, 1}, {"pause", s.Pause, 0}, {"prewarm", s.Prewarm, 0}, {"lifetime", s.Lifetime, 1}} {
		if t.v < t.lo || t.v > maxTicks {
			return fmt.Errorf("%s: %d ticks is outside %d to %d", t.name, t.v, t.lo, maxTicks)
		}
	}
	if s.Count < 0 || s.Count > maxCount {
		return fmt.Errorf("count: %d is outside 0 to %d", s.Count, maxCount)
	}
	if s.Count == 0 && len(s.Bursts) == 0 {
		return fmt.Errorf("emits nothing: set count or bursts")
	}
	for i, b := range s.Bursts {
		switch {
		case b.Count < 1 || b.Count > maxCount:
			return fmt.Errorf("bursts[%d].count: %d is outside 1 to %d", i, b.Count, maxCount)
		case b.At >= s.Duration:
			return fmt.Errorf("bursts[%d].at: %d is not before the duration of %d", i, b.At, s.Duration)
		case i > 0 && b.At <= s.Bursts[i-1].At:
			return fmt.Errorf("bursts[%d].at: %d is not after the previous burst", i, b.At)
		}
	}
	if err := s.Shape.validate(); err != nil {
		return err
	}
	if d := s.Direction.Len(); d != 0 && d < 1e-6 {
		return fmt.Errorf("direction: too short to normalise")
	} else if d == 0 && s.Spread != 0 {
		return fmt.Errorf("spread: needs a direction")
	}
	if s.Drag == 0 && s.Wind != (mgl32.Vec3{}) {
		return fmt.Errorf("wind: needs drag")
	}
	if f := s.Floor; f != nil {
		switch a := s.Acceleration; {
		case !within(f.Height, -maxExtent, maxExtent):
			return fmt.Errorf("floor.height: %v is outside %v to %v", f.Height, -maxExtent, maxExtent)
		case !within(f.Bounce, 0, 1):
			return fmt.Errorf("floor.bounce: %v is outside 0 to 1", f.Bounce)
		case !within(f.Friction, 0, 1):
			return fmt.Errorf("floor.friction: %v is outside 0 to 1", f.Friction)
		case f.Kill && (f.Bounce != 0 || f.Friction != 0):
			return fmt.Errorf("floor: kill excludes bounce and friction")
		case a[1] >= 0 || a[0] != 0 || a[2] != 0:
			return fmt.Errorf("floor: needs an acceleration straight down, not %v", a)
		case s.Drag != 0 || s.Wobble != (Wobble{}):
			return fmt.Errorf("floor: excludes drag and wobble")
		}
	}
	for i, k := range s.SizeOver {
		if !within(k.Scale, 0, maxExtent) {
			return fmt.Errorf("size_over[%d].scale: %v is outside 0 to %v", i, k.Scale, maxExtent)
		}
		if err := keyOrder("size_over", i, k.At, i > 0 && !(k.At > s.SizeOver[max(i, 1)-1].At)); err != nil {
			return err
		}
	}
	for i, k := range s.ColorOver {
		for j, v := range k.Color {
			if !within(v, 0, maxExtent) || j == 3 && v > 1 {
				return fmt.Errorf("color_over[%d].color: %v is out of range", i, k.Color)
			}
		}
		if err := keyOrder("color_over", i, k.At, i > 0 && !(k.At > s.ColorOver[max(i, 1)-1].At)); err != nil {
			return err
		}
	}
	return nil
}

func keyOrder(curve string, i int, at float32, behind bool) error {
	if !within(at, 0, 1) {
		return fmt.Errorf("%s[%d].at: %v is outside 0 to 1", curve, i, at)
	}
	if behind {
		return fmt.Errorf("%s[%d].at: %v is not after the previous key", curve, i, at)
	}
	return nil
}

func (s Shape) validate() error {
	used := map[string]Shape{
		"": {}, Point: {}, Sphere: {Radius: 1, Hollow: 1}, Box: {Half: mgl32.Vec3{1, 1, 1}},
		Disc: {Radius: 1, Hollow: 1}, Cone: {Radius: 1, Hollow: 1, Angle: 1},
	}
	u, ok := used[s.Kind]
	switch {
	case !ok:
		return fmt.Errorf("shape.kind: unknown kind %q", s.Kind)
	case s.Radius != 0 && u.Radius == 0:
		return fmt.Errorf("shape.radius: not used by kind %q", s.Kind)
	case s.Half != (mgl32.Vec3{}) && u.Half[0] == 0:
		return fmt.Errorf("shape.half: not used by kind %q", s.Kind)
	case s.Hollow != 0 && u.Hollow == 0:
		return fmt.Errorf("shape.hollow: not used by kind %q", s.Kind)
	case s.Angle != 0 && u.Angle == 0:
		return fmt.Errorf("shape.angle: not used by kind %q", s.Kind)
	}
	return nil
}

func (s *Source) period() uint64   { return uint64(s.Duration) + uint64(s.Pause) }
func (s *Source) maxLife() float64 { return float64(s.Lifetime) * (1 + float64(s.Vary.Lifetime)) }

func (s *Source) perCycle() int {
	n := s.Count
	for _, b := range s.Bursts {
		n += b.Count
	}
	return n
}

// peak bounds the particles alive at once: the most that can be born in a
// window as long as the longest life.
func (s *Source) peak() int {
	life, per := uint64(math.Ceil(s.maxLife())), s.perCycle()
	full, rest := life/s.period(), life%s.period()
	stream := uint64(s.Count)*min(rest, uint64(s.Duration))/uint64(s.Duration) + 1
	partial := min(uint64(per), stream+uint64(per-s.Count))
	n := full*uint64(per) + partial
	if s.Loops > 0 {
		n = min(n, uint64(s.Loops)*uint64(per))
	}
	return int(min(n, math.MaxInt32))
}
