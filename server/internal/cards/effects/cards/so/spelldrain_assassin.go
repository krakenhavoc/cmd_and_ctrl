package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spelldrain Assassin — Creature — Vampire Assassin {U}{B}{R}, 3/3 (Alchemy:
// New Capenna, S82 GAP8 g008, #6479):
//
//	"When Spelldrain Assassin enters the battlefield, choose an instant or
//	 sorcery card in your hand. It perpetually gains casualty 2."
//
// The gained casualty is a bundle this card registers (ADR 0093), granted
// perpetually (S7-04): an optional additional cost of the card's own wherever
// it is cast from (S8-02, game/perpetual_self_costs.go), recorded by its key
// on the cast, which the casualty copy reads (game/casualty.go), so the spell
// is copied when a creature with power 2 or greater is sacrificed for it
// (CR 702.153a).
//
// No simplification.
func init() {
	const key = "spelldrain-assassin/casualty"
	effects.Register(effects.Spec{
		OracleID:     "99f2b8e8-bbb5-48a4-a1a8-2bc001811096",
		Name:         "Spelldrain Assassin",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:               key,
			SelfOptionalCosts: []game.AdditionalCost{effects.Casualty(2)},
			Text:              "Casualty 2",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Spelldrain Assassin — choose an instant or sorcery card in your hand; it perpetually gains casualty 2",
				effects.Gap7ChooseInHand("choose-cards/spelldrain-assassin-casualty", "Spelldrain Assassin — choose an instant or sorcery card in your hand",
					func(c game.Card) bool { return c.IsInstant() || c.IsSorcery() },
					effects.Gap7PerpetualMods("Spelldrain Assassin", game.GrantAbilitiesMod(key)))),
		},
	})
}
