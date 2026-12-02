package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Naktamun — Plane — Amonkhet (March of the Machine Commander, S82 gap7 f002,
// #6479):
//
//	"Each creature card in your graveyard has embalm. Its embalm cost is
//	 equal to its mana cost. (Exile a creature card from your graveyard and
//	 pay its embalm cost: Create a token that's a copy of it, except it's a
//	 white Zombie in addition to its other types with no mana cost. Embalm
//	 only as a sorcery.)
//	 Whenever chaos ensues, you may discard a card. If you do, draw a card."
//
// A plane (ADR 0216 §6). The static is a graveyard zone grant (ADR 0093
// amendment 2026-10-13) read from the command zone while the plane is face up
// (CR 901.7, The Cave of Skulls' shape): each creature card the planar
// controller owns in their graveyard has embalm (CR 702.128a) for its own
// mana cost; a plane planeswalked away from takes the grant with it. The
// chaos ability (CR 311.7) is the shared "you may discard a card. If you do,
// draw a card": the discard comes first and the draw follows only from it.
//
// No simplification.
func init() {
	const grant = "naktamun/embalm"
	const label = "Naktamun — you may discard a card; if you do, draw a card"
	embalm := effects.Embalm("")
	embalm.Label = "Embalm — its mana cost, Exile this card from your graveyard: Create a token that's a copy of it, except it's white, it has no mana cost, and it's a Zombie in addition to its other types. Activate only as a sorcery."
	embalm.Cost = effects.Plus(effects.ItsManaCost(), effects.ExileThis())
	effects.Register(effects.Spec{
		OracleID:     "a2048704-0d22-435d-b819-269291f2981e",
		Name:         "Naktamun",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       grant,
			Zone:      game.ZoneGraveyard,
			Activated: []effects.ActivatedAbility{embalm},
			Text:      "Embalm. Its embalm cost is equal to its mana cost.",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.GrantAbilitiesInZone(game.ZoneGraveyard, effects.CardsYouOwn(effects.CreatureCard), grant),
				"Each creature card in your graveyard has embalm. Its embalm cost is equal to its mana cost."),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues(label, func(g *game.Game, item *game.StackItem) error {
				return effects.B39MayDiscardThenDraw(1, false, label, effects.DrawAsManyAsDiscarded)(effects.NewContext(g, item))
			}),
		},
	})
}
