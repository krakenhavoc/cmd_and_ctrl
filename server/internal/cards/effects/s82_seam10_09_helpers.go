package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam10_09_helpers.go — S10-09 (#6479): random targets II. A chosen
// number of random targets (game/random_target_announce.go) and a random
// target that depends on a type and an opponent rolled for an earlier one
// (game/rolled_target.go).

// XRandomTargets makes `spec` "X random targets": X targets drawn at
// random as the ability is activated, X announced with it (CR 602.2b) and
// read back with ctx.X(). Goblin Polka Band's "Tap any number of random
// target creatures" with "Pay {R} for each target": the number of targets
// is the X its {X} (red mana only) pays for. Activated abilities only.
func XRandomTargets(spec *game.TargetSpec) *game.TargetSpec {
	spec.CountFromX = true
	return ChosenAtRandom(spec)
}

// OfRolledTypeARandomOpponentControls makes `spec`, a random clause,
// "random target permanent of the same type that a random opponent
// controls" (Power Struggle), where the same type is the card type rolled
// for the earlier random target at `slot` (artifact, creature or land,
// among those it has) and the opponent is rolled among its controller's
// (the owner's Q23 reading, docs/rulings/un-readings.md).
func OfRolledTypeARandomOpponentControls(spec *game.TargetSpec, slot int) *game.TargetSpec {
	spec.Relation = &game.TargetRelation{Slot: slot, Kind: game.TargetRolledTypeRandomOpponent}
	return ChosenAtRandom(spec)
}

// TapTargetsFreezingSubtype taps each legal target, and each one of
// `subtype` that this tapped doesn't untap during its controller's next
// untap step: Goblin Polka Band's "Goblins tapped in this way do not untap
// during their controllers' next untap phases". A target that was already
// tapped was not tapped in this way.
func TapTargetsFreezingSubtype(ctx *Context, subtype, label string) error {
	var frozen []uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		c, ok := ctx.Game.LookupCardForEffect(t.ID)
		if !ok || c.Tapped {
			continue
		}
		if err := ctx.Game.TapTargetForEffect(t.ID); err != nil {
			return err
		}
		if c, ok = ctx.Game.LookupCardForEffect(t.ID); ok && c.Tapped && c.HasSubtype(subtype) {
			frozen = append(frozen, t.ID)
		}
	}
	if len(frozen) == 0 {
		return nil
	}
	return DoesntUntapNextUntapStep{Targets: frozen, Label: label}.Apply(ctx)
}
