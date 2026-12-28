package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Moira and Teshar — Legendary Creature — Phyrexian Spirit Bird {3}{W}{B},
// 4/5 (March of the Machine Commander):
//
//	"Flying
//	 Whenever you cast a historic spell, return target nonland permanent card
//	 from your graveyard to the battlefield. It gains haste. Exile it at the
//	 beginning of the next end step. If it would leave the battlefield, exile
//	 it instead of putting it anywhere else."
//
// Teshar's historic cast trigger with Whip of Erebos's return
// (ReturnForTheTurn): the card comes back, gains haste until end of turn, is
// exiled at the next end step by a delayed trigger, and is exiled instead of
// leaving any other way. A card
// that did not reach the battlefield (a target that left the graveyard, an
// Aura with nothing to enchant) gets none of the rider.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "445ad01c-c899-424d-8666-ee7bb2a6e535",
		Name:            "Moira and Teshar",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventCast},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B17HistoricSpellCastByYou(ev, source, g)
			},
			Targets: effects.TargetCardInGraveyard("target nonland permanent card from your graveyard",
				effects.YouOwn(), effects.Permanent(), effects.Nonland()),
			Key:    "Moira and Teshar — return a nonland permanent card to the battlefield; it gains haste and is exiled at the next end step",
			Effect: moiraAndTesharReturn,
		}},
	})
}

func moiraAndTesharReturn(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	return effects.ReturnForTheTurn{Target: item.Targets[0].ID, Name: "Moira and Teshar", ExileInsteadOfLeaving: true}.
		Apply(effects.NewContext(g, item))
}
