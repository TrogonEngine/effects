package effects

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/trogonengine/core/contracts/gfx"
)

// Weather advects world-space 3D sources without a Floor or Swirl. It
// supports the rain and snow presets. Callbacks must be pure and return
// finite values. Like Follow, Flow can receive negative prewarm ticks.
type Weather struct {
	// Flow adds drift in m/s to the authored motion. The second argument
	// is absolute simulation time in ticks at 60 Hz.
	Flow func(position mgl32.Vec3, tick float64) mgl32.Vec3
	// Height supplies the Y coordinate of a continuous ground or water
	// surface at world X and Z. A nil function disables collision.
	Height func(x, z float32) float32
	// On first contact, replace the particle with a fading ring for at
	// most RippleSeconds, within its original lifetime. RippleRadius is
	// the final radius in metres. A zero setting removes it on contact.
	RippleSeconds, RippleRadius float32
}

// AddShaders registers the stock ripple shader. Call alongside
// System.AddShaders before drawing a play with ripples.
func (w Weather) AddShaders(to ...gfx.ParticleShaders) error {
	if w.Height == nil || w.RippleSeconds <= 0 || w.RippleRadius <= 0 {
		return nil
	}
	shader, err := StockShader("trogon.ring")
	if err != nil {
		return err
	}
	for _, target := range to {
		if err := target.AddParticleShader(shader.Name, shader.WGSL); err != nil {
			return err
		}
	}
	return nil
}

type impact struct {
	ripple               bool
	age, seconds, radius float32
	normal               mgl32.Vec3
}

func (w *Weather) clearance(p vec3) float64 {
	return p[1] - float64(w.Height(float32(p[0]), float32(p[2])))
}

// Replay the same prefix on each seek. Fixed steps are anchored at birth,
// never at the last rendered frame. Use the analytical free trajectory and
// integrate only the external flow, capping terrain work for long lives.
func (w *Weather) trace(s *Source, start, v, phase vec3, born, t, life float64) (vec3, vec3, impact, bool) {
	if w.Height != nil && w.clearance(start) <= 0 {
		return vec3{}, vec3{}, impact{}, false
	}
	step := max(1./20, life/96)
	prev := start
	var drift vec3
	for i := 0; ; i++ {
		from := float64(i) * step
		to := min(t, float64(i+1)*step)
		var wind vec3
		if w.Flow != nil {
			wind = vec(w.Flow(prev.f32(), born+from*60))
		}
		at := func(seconds float64) (vec3, vec3) {
			pos, vel, _ := s.flight(start, v, phase, seconds)
			return pos.add(drift).add(wind.mul(seconds - from)), vel.add(wind)
		}
		pos, vel := at(to)
		if w.Height != nil && w.clearance(pos) <= 0 {
			if !(w.RippleSeconds > 0 && w.RippleRadius > 0) || t-to >= float64(w.RippleSeconds) {
				return vec3{}, vec3{}, impact{}, false
			}
			// Solve on the actual trajectory. Keep the original flow
			// sample throughout the segment, including partial ticks.
			lo, hi := from, to
			for range 12 {
				mid := (lo + hi) * .5
				p, _ := at(mid)
				if w.clearance(p) > 0 {
					lo = mid
				} else {
					hi = mid
					pos = p
				}
			}
			seconds := t - hi
			if seconds >= float64(w.RippleSeconds) {
				return vec3{}, vec3{}, impact{}, false
			}
			x, z := float32(pos[0]), float32(pos[2])
			h := max(.01, w.RippleRadius*.25)
			n := mgl32.Vec3{w.Height(x-h, z) - w.Height(x+h, z), 2 * h, w.Height(x, z-h) - w.Height(x, z+h)}.Normalize()
			pos[1] = float64(w.Height(x, z))
			hit := impact{ripple: true, age: float32(seconds / float64(w.RippleSeconds)), seconds: float32(seconds), radius: w.RippleRadius, normal: n}
			return pos.add(vec(n).mul(.003)), vec3{}, hit, true
		}
		if to == t {
			return pos, vel, impact{}, true
		}
		prev = pos
		drift = drift.add(wind.mul(to - from))
	}
}

func (hit impact) append(p *gfx.FramePacket, id uint32, layer int32, q Particle) {
	// Choose a horizontal reference away from the normal to handle
	// steep ground. Right cross Up points along the estimated normal.
	axis := mgl32.Vec3{0, 0, 1}
	if math.Abs(float64(hit.normal[2])) > .9 {
		axis = mgl32.Vec3{1, 0, 0}
	}
	right := hit.normal.Cross(axis).Normalize()
	radius := hit.radius * (.1 + .9*hit.age)
	q.Color[3] *= 1 - hit.age
	look := Look{Shader: "trogon.ring"}
	p.Billboards = append(p.Billboards, gfx.Billboard{
		Position: q.Position, Center: q.Position, Right: right, Up: hit.normal.Cross(right),
		HalfSize: mgl32.Vec2{radius, radius}, Color: q.Color, Emitter: id, Layer: layer,
		Look: look.index(p, nil), Seed: q.Seed, Age: hit.age, Seconds: hit.seconds,
	})
}
