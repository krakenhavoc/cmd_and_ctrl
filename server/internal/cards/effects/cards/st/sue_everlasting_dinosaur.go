package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sue, Everlasting Dinosaur — Legendary Creature — Dinosaur {3}{R}{G}{W},
// 7/6 (Unknown Event playtest, S82 seam S8-09, #6479):
//
//	"Trample
//	 Each creature card in your graveyard has fossilize. Its fossilize cost
//	 is equal to its mana cost minus {2}.
//	 Fossilize {R}{G}{W} (Return this card from your graveyard to the
//	 battlefield with a finality counter on it. It's an artifact and not a
//	 creature.)"
//
// Fossilize is defined by its reminder text (it is not in the Comprehensive
// Rules): an activated ability that functions from a graveyard, with no
// timing restriction (Fossilize). Sue's own is printed; the static grants
// the same row to every creature card Sue's controller owns in their
// graveyard (a graveyard zone grant, ADR 0093 amendment 2026-10-13) priced
// at that card's mana cost less {2} generic, coloured symbols kept and never
// below {0} (ItsManaCostMinus, S8-09). Sue in the graveyard is not granted
// the row by itself: the static functions only on the battlefield. The
// returned permanent has a finality counter (CR 122.1h) and is an artifact
// and not a creature for as long as it stays.
//
// No simplification.
func init() {
	const grant = "sue-everlasting-dinosaur/fossilize"
	effects.Register(effects.Spec{
		OracleID:        "fd641846-ab14-40c3-9fe9-fa0745724f5c",
		Name:            "Sue, Everlasting Dinosaur",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Grants: []effects.AbilityGrant{{
			Key:       grant,
			Zone:      game.ZoneGraveyard,
			Activated: []effects.ActivatedAbility{effects.FossilizeCostingItsManaCostMinus(2)},
			Text:      "Fossilize. Its fossilize cost is equal to its mana cost minus {2}.",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.GrantAbilitiesInZone(game.ZoneGraveyard, effects.CardsYouOwn(effects.CreatureCard), grant),
				"Each creature card in your graveyard has fossilize. Its fossilize cost is equal to its mana cost minus {2}."),
		},
		Activated: []effects.ActivatedAbility{effects.Fossilize("{R}{G}{W}")},
	})
}
