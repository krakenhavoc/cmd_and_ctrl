package cardsw

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wizard from Beyond — Legendary Enchantment — Background {W}{U}{B}{R}{G}
// (Mystery Booster playtest 2022, S82 GAP7 batch f237, seam S7-22, #6479):
//
//	"Create a Character (Any nonlegendary creature can choose this as its
//	 Background. It becomes legendary and can be your commander.)
//	 Commander creatures you own are Clerics, Rogues, Warriors, and Wizards
//	 in addition to their other types.
//	 As long as you have a full party, if an ability of a creature you
//	 control triggers, that ability triggers an additional time."
//
// Create a Character is a deck-construction rule (CR 903.3a): the deck
// checker pairs this Background with any nonlegendary creature card, which
// becomes eligible to be a commander (deck/commander_variants.go), and as
// the game begins that creature becomes legendary for the rest of the game,
// in every zone (Spec.PromotesCommanderPartner, S7-22). A creature with
// "Choose a Background" may still choose it under CR 702.124k.
//
// The type line is a layer 4 addition to every commander creature on the
// battlefield its controller owns, so it makes a full party by itself when
// one is there. The doubler is Roaming Throne's shape: a triggered ability
// of a creature you control, read through the source's last-known
// characteristics, triggers an additional time while you have a full party
// (CR 700.8), counted as the ability triggers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                 "605fb066-5b1b-402a-aece-b2970c80caba",
		Name:                     "Wizard from Beyond",
		Completeness:             effects.CompletenessFull,
		PromotesCommanderPartner: true,
		Static: []game.StaticAbility{{
			Label: "Commander creatures you own are Clerics, Rogues, Warriors, and Wizards in addition to their other types.",
			Layer: game.Layer4Type,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.CommanderForEffect() && !target.IsToken() && target.IsCreature() && target.CommanderPlayer() == source.Controller
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				for _, sub := range []string{"Cleric", "Rogue", "Warrior", "Wizard"} {
					if !slices.ContainsFunc(c.Subtypes, func(s string) bool { return strings.EqualFold(s, sub) }) {
						c.Subtypes = append(c.Subtypes, sub)
					}
				}
			},
		}},
		TriggerDoublers: []game.TriggerDoubler{wizardFromBeyondDoubler()},
	})
}

// wizardFromBeyondDoubler is the last line.
func wizardFromBeyondDoubler() game.TriggerDoubler {
	d := effects.DoublesAbilitiesOf(nil, effects.DoublesAbilitiesOfOptions{
		SourceMatch: func(g *game.Game, q game.TriggerDoublingQuery) bool {
			src := effects.CharacteristicCard(q.Source.InstanceID, q.Source, q.SourceLKI)
			return src.IsCreature() && effects.FinB9HasFullParty(g, q.DoublerLKI.Controller)
		},
	})
	d.Label = "Wizard from Beyond"
	d.RowLabel = "As long as you have a full party, abilities of creatures you control trigger an additional time."
	return d
}
