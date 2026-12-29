package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soul Shredder — Artifact — Vehicle {2}, 2/2 (Alchemy: Duskmourn, S82 GAP7
// f121, #6479):
//
//	"Haste
//	 Whenever one or more other creatures die, Soul Shredder perpetually gets
//	 +1/+1. This ability also triggers if Soul Shredder is in your graveyard.
//	 Crew 1
//	 {1}, Sacrifice two creatures: Return Soul Shredder from your graveyard to
//	 the battlefield. Activate only as a sorcery."
//
// One trigger for the batch of creatures that die together (CR 603.2c), from
// the battlefield and from your graveyard, changing the card where it is
// (S7-04). The graveyard ability is the engine's graveyard activation: the
// sacrifice is a cost, any two creatures you control, at sorcery speed.
//
// No simplification.
func init() {
	grow := func(g *game.Game, item *game.StackItem) error {
		z := g.FindCardZoneForEffect(item.SourceCardID)
		if z == nil || (z.Kind != game.ZoneBattlefield && z.Kind != game.ZoneGraveyard) {
			return nil
		}
		return effects.PerpetuallyModifyCard(effects.NewContext(g, item), item.SourceCardID, game.ModifyPTMod(1, 1))
	}
	// The printed ability works from the battlefield and from your graveyard;
	// the engine declares a zone per row, so it is one row for each.
	onBattlefield := effects.OncePerBatch(effects.On(game.EventLTB, effects.AnotherCreatureDied,
		"Soul Shredder — it perpetually gets +1/+1", grow))
	inGraveyard := effects.InGraveyard(effects.OncePerBatch(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return effects.AnotherCreatureDied(ev, source, lki, g) && effects.FuriousForebearWasInGraveyard(ev, source, lki, g)
	}, "Soul Shredder — it perpetually gets +1/+1 (from your graveyard)", grow)))
	effects.Register(effects.Spec{
		OracleID:        "1b7e0a9d-cc3d-45ae-a323-177860503852",
		Name:            "Soul Shredder",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered:       []game.TriggeredAbility{effects.WatchingCreaturesLeave(onBattlefield), effects.WatchingCreaturesLeave(inGraveyard)},
		Activated: []effects.ActivatedAbility{{
			Label:        "{1}, Sacrifice two creatures: Return Soul Shredder from your graveyard to the battlefield. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.ManaCost("{1}"), effects.SacrificeN(2, "two creatures", effects.Creature())),
			Zones:        []game.ZoneKind{game.ZoneGraveyard},
			SorcerySpeed: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				if z := g.FindCardZoneForEffect(item.SourceCardID); z == nil || z.Kind != game.ZoneGraveyard {
					return nil
				}
				return effects.ReturnFromGraveyard{Target: item.SourceCardID, Dest: game.ZoneBattlefield}.Apply(effects.NewContext(g, item))
			},
		}, {
			// Appended after the graveyard row so that row keeps its index.
			Label:   "Crew 1",
			Cost:    effects.CrewCost(1),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect("Soul Shredder"),
		}},
	})
}
