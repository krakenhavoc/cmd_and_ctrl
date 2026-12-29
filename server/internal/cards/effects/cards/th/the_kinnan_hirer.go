package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Kinnan Hirer — Legendary Creature — Bird Druid {3}{G}{U}, 2/2 (Unknown
// Event playtest, S82 GAP11 seam S11-13, #6479):
//
//	"Flying, vigilance
//	 Whenever The Kinnan Hirer enters or deals combat damage to a player,
//	 create a Kinnan, Bonder Prodigy token, except it's not legendary.
//	 {T}: Add one mana of any color.
//	 {5}{G}{U}: Activate the 5GU ability of each creature named Kinnan,
//	 Bonder Prodigy you control."
//
// The token is Kinnan's printed record (NamedCardToken, conjurable_cards.go)
// with Legendary taken off its type line (CR 707.9b), and its oracle ID is
// Kinnan's, so the catalog gives it both of Kinnan's abilities.
//
// The last ability is built on the owner's Q30 reading
// (docs/rulings/un-readings.md): each activation is a real activation and its
// {5}{G}{U} is paid again (CR 602.2); one you can't pay is not activated.
// game.ActivateAbilityCostingForEffect runs each Kinnan's {5}{G}{U} row
// through the ordinary activation path, paid from the pool and then by the
// auto-tapper, so each Kinnan ability goes on the stack above nothing of its
// own and resolves as Kinnan's.
const (
	theKinnanHirerKinnan  = "Kinnan, Bonder Prodigy"
	theKinnanHirerCost    = "{5}{G}{U}"
	theKinnanHirerReading = "Each Kinnan's ability is a real activation whose {5}{G}{U} is paid again, and one you can't pay is not activated."
)

func init() {
	effects.CheckNamedCardTokens("The Kinnan Hirer", theKinnanHirerKinnan)
	effects.Register(effects.Spec{
		OracleID:        "82b968a3-8ee5-46cb-93d4-e0ee1a9c6494",
		Name:            "The Kinnan Hirer",
		Completeness:    effects.CompletenessFull,
		Caveats:         []string{theKinnanHirerReading},
		CaveatIsReading: true,
		PrintedKeywords: []string{"flying", "vigilance"},
		Triggered: []game.TriggeredAbility{{
			Watches:  []game.EventKind{game.EventETB, game.EventDealDamage},
			OwnEntry: true, // its entry half is its own alone (#9970)
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B26SelfEnteredOrDealtCombatDamageToPlayer(ev, source, g)
			},
			Key:    "The Kinnan Hirer — create a Kinnan, Bonder Prodigy token, except it's not legendary",
			Effect: theKinnanHirerToken,
		}},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U|B|R|G}",
			Label:    "{T}: Add one mana of any color",
		}},
		Activated: []effects.ActivatedAbility{{
			Label: "{5}{G}{U}: Activate the 5GU ability of each creature named Kinnan, Bonder Prodigy you control.",
			// The activations it makes are Kinnan's, whose row answers
			// nothing but value (kinnan_bonder_prodigy.go).
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost(theKinnanHirerCost),
			Effect:  theKinnanHirerActivateKinnans,
		}},
	})
}

// theKinnanHirerToken creates one nonlegendary Kinnan, Bonder Prodigy token.
func theKinnanHirerToken(g *game.Game, item *game.StackItem) error {
	tmpl := effects.NamedCardToken(theKinnanHirerKinnan)
	tmpl.TypeLine = effects.RemoveLegendaryFromTypeLine(tmpl.TypeLine)
	return effects.CreateTokenCopies(effects.NewContext(g, item), uuid.Nil, tmpl, 1)
}

// theKinnanHirerActivateKinnans activates the {5}{G}{U} ability of each
// creature named Kinnan, Bonder Prodigy its controller controls, each paid
// again (Q30).
func theKinnanHirerActivateKinnans(g *game.Game, item *game.StackItem) error {
	var kinnans []uuid.UUID
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == item.Controller && c.IsCreature() && game.CardNameMatches(*c, theKinnanHirerKinnan) {
			kinnans = append(kinnans, c.InstanceID)
		}
	}
	for _, id := range kinnans {
		g.ActivateAbilityCostingForEffect(item.Controller, id, theKinnanHirerCost)
	}
	return nil
}
