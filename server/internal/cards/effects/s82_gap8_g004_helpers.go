package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g004_helpers.go — S82 GAP8 batch g004 (#6479).

// ACreatureYouControlDealtCombatDamageToAPlayer is "a creature you control deals
// combat damage to a player" (Rith, the Awakener Avatar; Pep, Raucous Raider):
// one trigger per damage event, the damage source a creature its controller
// controls as the damage was dealt.
func ACreatureYouControlDealtCombatDamageToAPlayer(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 || g.PlayerByIDForEffect(ev.Target) == nil {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.Source)
	return ok && c.IsCreature() && c.Controller == source.Controller
}

// PepBecomesAnArtifact is Pep, Raucous Raider's "it perpetually becomes an
// artifact if it's a nonland permanent card", told the card the exile put into
// exile. An on-disk key: never renamed, never reused.
var PepBecomesAnArtifact = CardTail("tail/gap8-g004-pep-becomes-an-artifact", func(ctx *Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok || c.IsLand() || !c.IsPermanent() {
			continue
		}
		if err := Gap7PerpetuallyBecomesOnly(ctx, id, "Artifact"); err != nil {
			return err
		}
	}
	return nil
})
