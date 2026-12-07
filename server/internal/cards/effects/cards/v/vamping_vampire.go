package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vamping Vampire — Creature — Vampire Advisor {2}{B} 2/2 (Unknown Event
// playtest, GAP9 seam S9-19, #6479):
//
//	"Flying, lifelink
//	 Plot {2}{B}
//	 Whenever you cast a spell while this card is exiled, put a stall
//	 counter on it.
//	 When this creature enters, it deals damage equal to the number of
//	 stall counters that were on it to target creature an opponent
//	 controls."
//
// The cast trigger functions from exile (TriggeredAbility.Zones), plotted
// or not, and never on the card's own cast: by then it is on the stack
// (CR 601.2a). Its counters stay behind when it leaves exile (CR 400.7),
// so the entry trigger reads how many were on it when it did
// (effects.CountersItHadInExile): zero when it came from a hand, or from
// anywhere other than exile.
//
// No simplification.
func init() {
	const stall = "stall"
	gather := effects.WheneverYouCast(nil, "Vamping Vampire — put a stall counter on it", func(g *game.Game, item *game.StackItem) error {
		return g.AddCounterByForEffect(item.Controller, item.SourceCardID, stall, 1)
	})
	gather.Zones = []game.ZoneKind{game.ZoneExile}
	inner := gather.AppliesTo
	gather.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return ev.CardID != source.InstanceID && inner(ev, source, lki, g)
	}
	effects.Register(effects.Spec{
		OracleID:        "b71c544b-ba8f-4924-848d-fa0e897dfe94",
		Name:            "Vamping Vampire",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "lifelink"},
		SpecialActions:  []game.SpecialAction{effects.Plot("{2}{B}")},
		Triggered: []game.TriggeredAbility{
			gather,
			effects.Targeting(effects.WhenThisEnters("Vamping Vampire — it deals damage equal to the stall counters that were on it to target creature an opponent controls",
				func(g *game.Game, item *game.StackItem) error {
					n := effects.CountersItHadInExile(g, item.SourceCardID, stall)
					if n <= 0 {
						return nil
					}
					return effects.DamageToFirstTarget(n)(g, item)
				}),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls())),
		},
	})
}
