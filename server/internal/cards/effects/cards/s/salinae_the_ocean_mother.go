package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Salinae, the Ocean Mother — Legendary Creature — Whale God {6}{U}{U}, 5/7
// (Nauctis: The Sunken Realm, #6479):
//
//	"This spell costs {X} less to cast, where X is your devotion to blue.
//	 Trample
//	 Whenever you cast an artifact or creature spell, copy it, except the
//	 copy is a 1/1 Fish creature in addition to its other types. (The copy
//	 becomes a token.)"
//
// The reduction is Marshmist Titan's, read for blue. The copy is Donal's
// (CopySpell from last-known information, CR 707.10, so a spell countered in
// response is still copied), with an exception that sets the copiable power
// and toughness to 1/1 and adds the creature card type and the Fish subtype
// (CR 707.9b): an artifact spell's copy is a 1/1 Fish artifact creature. A
// copy of a permanent spell becomes a token as it resolves (CR 707.10f). The
// trigger is mandatory and has no per-turn limit.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "763382f5-146b-45aa-a306-03406dd6abd6",
		Name:            "Salinae, the Ocean Mother",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(func(q game.CostQuery) int { return effects.DevotionToColors(q.Game, q.Controller, "U") },
				"This spell costs {X} less to cast, where X is your devotion to blue."),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Actor != source.Controller {
					return false
				}
				spell, ok := g.LookupCardForEffect(ev.CardID)
				return ok && effects.Or(effects.Artifact(), effects.Creature())(g, source.Controller, game.ThroughTextOf(source, spell))
			}, "Salinae, the Ocean Mother — copy that spell, except the copy is a 1/1 Fish creature in addition to its other types",
				salinaeCopy),
		},
	})
}

func salinaeCopy(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	return effects.CopySpell{
		StackID:       ctx.Trigger().Event.CardID,
		FromLastKnown: true,
		Except: func(v *game.PrintedValues) {
			v.SetPowerToughness(1, 1)
			v.AddCardType("Creature")
			v.AddSubtype("Fish")
		},
	}.Apply(ctx)
}
