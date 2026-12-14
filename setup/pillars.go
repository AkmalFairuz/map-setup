package setup

import (
	"strconv"

	"github.com/akmalfairuz/map-setup/setup/step"
	"github.com/df-mc/dragonfly/server/block/cube"
)

// PillarsConfig holds the positions of a Pillars of Fortune map. The other keys of its config.yml (limits and
// cage glass) are written by df-pillars' map generator and kept as they are.
type PillarsConfig struct {
	Mid     *YamlNode   `yaml:"mid"`
	Spawns  []*YamlNode `yaml:"spawns"`
	Pillars []*YamlNode `yaml:"pillars"`
}

func NewPillarsSetup(name string) ISetup {
	var v PillarsConfig
	return &Setup[PillarsConfig]{
		Name:  name,
		Steps: PillarsSteps(),
		Value: &v,
	}
}

// PillarsSteps asks for the top block of each of the 12 pillars, then the middle of the arena.
func PillarsSteps() []step.Step[PillarsConfig] {
	var steps []step.Step[PillarsConfig]
	for i := 1; i <= 12; i++ {
		steps = append(steps, step.New(
			"Pillar Top Block-"+strconv.Itoa(i),
			func(c *PillarsConfig, pos cube.Pos) {
				c.Pillars = append(c.Pillars, posToNode(pos))
				pos[1] += 1
				c.Spawns = append(c.Spawns, posToNode(pos))
			},
		))
	}
	steps = append(steps, step.New("Set Mid Position", func(c *PillarsConfig, pos cube.Pos) {
		c.Mid = posToNode(pos)
	}))
	return steps
}
