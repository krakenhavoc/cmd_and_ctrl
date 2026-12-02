package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d049_helpers.go — shared bodies for the Onslaught cards of GAP5
// batch d049 (#5610).

// ThisOrAnotherSubtypeDied is the condition of "Whenever this creature or
// another <subtype> dies": the source itself, or any creature (whoever
// controlled it) that was of the subtype as it last existed on the
// battlefield (CR 603.10a).
func ThisOrAnotherSubtypeDied(subtype string) func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		dead, ok := DiedCreature(ev, g)
		if !ok {
			return false
		}
		if ev.CardID == source.InstanceID {
			return true
		}
		return LeftAsSubtype(ev, dead, source.TextSubtype(subtype))
	}
}

// GainControlOfTheFirstLegalCardTarget is "gain control of target creature"
// with no stated duration (CR 611.2a): the tail of a sacrifice-then trigger.
func GainControlOfTheFirstLegalCardTarget(ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			return GainControl{Target: t.ID, Duration: game.IndefiniteDuration(), Label: "gain control of target creature"}.Apply(ctx)
		}
	}
	return nil
}

// CreaturesOfTypeAnyone lists every creature on the battlefield of
// creature type t, whoever controls it, in battlefield order. Reads
// through Card.HasSubtype, so a changeling counts for every type
// (CR 702.73a).
func CreaturesOfTypeAnyone(g *game.Game, t string) []uuid.UUID {
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.IsCreature() && c.HasSubtype(t) {
			ids = append(ids, c.InstanceID)
		}
	}
	return ids
}
