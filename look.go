package effects

import (
	"embed"
	"fmt"
	"slices"
	"strings"

	"github.com/go-gl/mathgl/mgl32"

	"github.com/trogonengine/core/contracts/gfx"
)

// Look is how a source's particles are shaded. The zero Look is a soft disc
// that glows with its own colour.
type Look struct {
	// Shader names one of the effect's Shaders or of [StockShaders]. Any other
	// name must be added to the renderer by the program.
	Shader string `json:"shader,omitzero"`
	// Params are the shader's own settings.
	Params mgl32.Vec4 `json:"params,omitzero"`
	// Additive adds the colour to what is behind, for fire and magic.
	Additive bool `json:"additive,omitzero"`
	// Light, Scatter and Round are in [0, 1]: how much of the colour takes
	// the scene's light, how much light passes through, and how the surface
	// bends from a flat card to a ball.
	Light   float32 `json:"light,omitzero"`
	Scatter float32 `json:"scatter,omitzero"`
	Round   float32 `json:"round,omitzero"`
}

// Shader is a particle shader that travels with its effect. See
// [gfx.ParticleShaders] for what the WGSL defines.
type Shader struct {
	Name string `json:"name"`
	WGSL string `json:"wgsl"`
}

//go:embed shaders/*.wgsl
var stockShaders embed.FS

// StockShaders lists the particle shaders that come with the module:
//
//	trogon.smoke   torn puff; params: raggedness, noise scale
//	trogon.flame   rising tongue; params: raggedness, noise scale
//	trogon.streak  hot line along a stretched particle
//	trogon.ring    circle; params: width
//	trogon.star    sparkle; params: points, sharpness
//	trogon.bolt    lightning along the particle; params: jaggedness, width
//	trogon.drop    water drop with a highlight
//	trogon.shard   solid chunk; params: sides, roughness
//	trogon.rune    turning magic circle; params: spokes, turns per second
func StockShaders() []string {
	files, _ := stockShaders.ReadDir("shaders") // embedded: cannot fail
	var names []string
	for _, f := range files {
		names = append(names, "trogon."+strings.TrimSuffix(f.Name(), ".wgsl"))
	}
	return names
}

// StockShader returns the text of one of [StockShaders], to use as the start
// of a shader of your own.
func StockShader(name string) (Shader, error) {
	file, ok := strings.CutPrefix(name, "trogon.")
	text, err := stockShaders.ReadFile("shaders/" + file + ".wgsl")
	if !ok || err != nil {
		return Shader{}, fmt.Errorf("effects: unknown stock shader %q", name)
	}
	return Shader{Name: name, WGSL: string(text)}, nil
}

// AddShaders gives the renderer, the 2D scene or both every shader the effect
// needs: its own and the stock ones its sources name. Call it between frames,
// before the effect is first drawn, and again after a shader changes.
func (sys *System) AddShaders(to ...gfx.ParticleShaders) error {
	need := slices.Clone(sys.effect.Shaders)
	for i := range sys.effect.Sources {
		name := sys.effect.Sources[i].Look.Shader
		if slices.ContainsFunc(need, func(s Shader) bool { return s.Name == name }) {
			continue
		}
		if s, err := StockShader(name); err == nil {
			need = append(need, s)
		}
	}
	for _, t := range to {
		for _, s := range need {
			if err := t.AddParticleShader(s.Name, s.WGSL); err != nil {
				return fmt.Errorf("effects: effect %q: shader %q: %w", sys.effect.Name, s.Name, err)
			}
		}
	}
	return nil
}

// index returns the look's number in the packet, adding it if it is new.
func (l *Look) index(p *gfx.FramePacket) uint32 {
	g := gfx.ParticleLook{Shader: gfx.ParticleShaderOf(l.Shader), Params: l.Params, Additive: l.Additive, Light: l.Light, Scatter: l.Scatter, Round: l.Round}
	if g == (gfx.ParticleLook{}) {
		return 0
	}
	i := slices.Index(p.Looks, g)
	if i < 0 {
		i = len(p.Looks)
		p.Looks = append(p.Looks, g)
	}
	return uint32(i) + 1
}
