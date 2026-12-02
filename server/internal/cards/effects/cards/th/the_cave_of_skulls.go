package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Cave of Skulls — Plane — Earth (Doctor Who, S82 #5473):
//
//	"Each creature card in your graveyard has scavenge. The scavenge cost is
//	 equal to its mana cost. (Exile a creature card from your graveyard and
//	 pay its mana cost: Put a number of +1/+1 counters equal to that card's
//	 power on target creature. Scavenge only as a sorcery.)
//	 Whenever chaos ensues, create two 1/1 white Warrior creature tokens."
//
// A plane (ADR 0216 §6). The static is Varolz, the Scar-Striped's
// graveyard grant read from the command zone (CR 901.7): a bundle row on
// every creature card the planar controller owns in their graveyard, so a
// new planar controller (CR 901.6) gets it and the old one loses it, and
// a plane planeswalked away from takes it with it. The chaos ability is
// the ordinary token clause.
//
// No simplification.
func init() {
	const grant = "the-cave-of-skulls/scavenge"
	scavenge := effects.Scavenge("")
	scavenge.Label = "Scavenge — its mana cost, Exile this card from your graveyard: Put a number of +1/+1 counters equal to this card's power on target creature. Activate only as a sorcery."
	scavenge.Cost = effects.Plus(effects.ItsManaCost(), effects.ExileThis())
	effects.Register(effects.Spec{
		OracleID:     "6ad7027a-5f13-4833-bb88-879ba8830720",
		Name:         "The Cave of Skulls",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       grant,
			Zone:      game.ZoneGraveyard,
			Activated: []effects.ActivatedAbility{scavenge},
			Text:      "Scavenge. The scavenge cost is equal to its mana cost.",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.GrantAbilitiesInZone(game.ZoneGraveyard, effects.CardsYouOwn(effects.CreatureCard), grant),
				"Each creature card in your graveyard has scavenge. The scavenge cost is equal to its mana cost."),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("The Cave of Skulls — create two 1/1 white Warrior creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white Warrior"), N: 2})),
		},
	})
}
