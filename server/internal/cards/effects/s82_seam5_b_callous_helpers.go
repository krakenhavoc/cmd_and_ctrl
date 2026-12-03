package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// NotOfTheChosenType narrows a clause to the objects WITHOUT the creature
// type chosen for its own source (game.TargetSpec.NotOfSourcesChosenType):
// "target creature that isn't of the chosen type" (Callous Oppressor). The
// source is read live, or as it last existed once it has left (CR 608.2h). A
// source with no type chosen admits every candidate. Wrap the whole clause:
//
//	Targets: NotOfTheChosenType(TargetCreature("target creature that isn't of the chosen type"))
func NotOfTheChosenType(spec *game.TargetSpec) *game.TargetSpec {
	spec.NotOfSourcesChosenType = true
	return spec
}
