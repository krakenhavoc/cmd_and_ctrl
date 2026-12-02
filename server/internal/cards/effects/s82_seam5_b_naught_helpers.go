package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// WithTheChosenName narrows a clause to the objects with the card name chosen
// for its own source as it entered (game.TargetSpec.OfSourcesChosenName):
// "target spell with the chosen name" (Declaration of Naught). The source is
// read live, or as it last existed once it has left (CR 608.2h), and a source
// with no name chosen admits nothing. Wrap the whole clause:
//
//	Targets: WithTheChosenName(TargetSpell("target spell with the chosen name"))
func WithTheChosenName(spec *game.TargetSpec) *game.TargetSpec {
	spec.OfSourcesChosenName = true
	return spec
}
