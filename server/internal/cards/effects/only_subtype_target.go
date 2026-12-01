package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// only_subtype_target.go — #5639 (S82 seam target-clause-only-subtype):
// a target clause that declares the one subtype it can target, and the bar
// that reads it (game.TargetSpec.OnlySubtype, game.SourceTargetingBar's
// OnlySubtypeClause).
//
//	Word of Blasting ("Destroy target Wall."):
//	    Targets: OnlyTargets("Wall", TargetPermanent("target Wall", HasSubtype("Wall")))
//
//	Wall of Shadows ("can't be the target of spells that can target only
//	Walls or of abilities that can target only Walls"):
//	    Static: []game.StaticAbility{CantBeTargetedByOnlySubtype("Wall", text)}
//
// Declare it only when EVERY target clause of the spell or ability (of the
// chosen mode) names the subtype: Glyph of Delusion's "target creature that
// target Wall blocked this turn" can target a non-Wall, so neither of its
// clauses declares it.

// OnlyTargets marks `spec` as a clause that can target only `subtype`, and
// returns it.
func OnlyTargets(subtype string, spec *game.TargetSpec) *game.TargetSpec {
	if spec != nil {
		spec.OnlySubtype = subtype
	}
	return spec
}

// CantBeTargetedByOnlySubtype is "~ can't be the target of spells that can
// target only <subtype>s or of abilities that can target only <subtype>s"
// (Wall of Shadows). Both halves, from any source: only the clause matters.
func CantBeTargetedByOnlySubtype(subtype, label string) game.StaticAbility {
	return selfTargetingBar(game.SourceTargetingBar{
		Label:             label,
		Quality:           game.ProtectionQuality{Kind: game.ProtectionQualityEverything, Printed: "everything"},
		Spells:            true,
		Abilities:         true,
		OnlySubtypeClause: subtype,
	})
}
