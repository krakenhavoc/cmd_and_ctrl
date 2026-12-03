package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Prototype X-8 — Legendary Artifact Creature — Robot Octopus {8}{U}{B},
// 8/8 (Alchemy: Edge of Eternities; S82 GAP7 batch f185, #6479):
//
//	"This spell costs {2} less to cast for each creature card in your
//	 graveyard.
//	 Whenever another creature you control enters, if you cast it,
//	 sacrifice it. Conjure a duplicate of it onto the battlefield. The
//	 duplicate perpetually becomes a Robot artifact in addition to its
//	 other types."
//
// The reduction is Cyan, Vengeful Samurai's count at {2} a card
// (generic only, floored at zero by the engine). "If you cast it" is the
// catalog's one reading (B16EnteredFromStack): the creature entered from
// the stack and its cast record names its controller. The trigger notes
// the entering OBJECT as it triggers, so "sacrifice it" sacrifices only
// that object if it is still on the battlefield under your control (CR
// 400.7, CR 701.21a); the duplicate (S7-13) is made either way, from the
// card wherever it is now, and enters under your control through the
// ordinary entry. Its perpetual Robot artifact change (S7-04) is the
// duplicate's keyed tail, so a duplicate whose entry paused on a prompt
// still gets it. The duplicate was not cast, so it does not trigger this
// ability again.
//
// No simplification.
func init() {
	const label = "Prototype X-8 — sacrifice it and conjure a Robot artifact duplicate onto the battlefield"
	t := effects.On(game.EventETB, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return effects.AnotherCreatureEnteredUnderYourControl(ev, source, lki, g) && effects.B16EnteredFromStack(g, ev.CardID)
	}, label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		obj := item.Params.Object
		if c, ok := g.LookupCardForEffect(obj.ID); ok && c.ObjectEpoch == obj.Epoch && c.Controller == ctx.Controller() {
			if z := g.FindCardZoneForEffect(obj.ID); z != nil && z.Kind == game.ZoneBattlefield {
				if err := g.SacrificePermanentForEffect(obj.ID); err != nil {
					return err
				}
			}
		}
		_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneBattlefield, ctx.Tail(prototypeX8Robot), obj.ID)
		return err
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	effects.Register(effects.Spec{
		OracleID:     "ef04a87f-29bd-4511-948f-e30bbf0d06fe",
		Name:         "Prototype X-8",
		Completeness: effects.CompletenessFull,
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(func(q game.CostQuery) int { return 2 * effects.CreatureCardsInYourGraveyard(q) },
				"This spell costs {2} less to cast for each creature card in your graveyard."),
		},
		Triggered: []game.TriggeredAbility{t},
	})
}

// prototypeX8Robot is "The duplicate perpetually becomes a Robot artifact
// in addition to its other types". An on-disk key.
var prototypeX8Robot = effects.PerpetualOnDuplicates("s82-gap7-f185/prototype-x-8-robot", func(ctx *effects.Context) []game.Mod {
	return []game.Mod{game.AddTypesMod("Artifact"), game.AddSubtypesMod(ctx.TextSubtypes("Robot")...)}
})
