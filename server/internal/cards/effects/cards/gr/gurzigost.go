package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gurzigost — Creature — Beast {3}{G}{G}, 6/8 (Torment, S82 gap d003, #5612):
//
//	"At the beginning of your upkeep, sacrifice this creature unless you put two
//	 cards from your graveyard on the bottom of your library.
//	 {G}{G}, Discard a card: You may have this creature assign its combat damage
//	 this turn as though it weren't blocked."
//
// Anurid Scavenger's upkeep tax at two cards, from the controller's own graveyard
// alone (OwnGraveyardToLibraryBottomPayment). The ability is a layer 6 grant of
// the "as though it weren't blocked" permission until end of turn; the "may" is
// asked as the damage is assigned (CR 510.1c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "835733a2-3738-4fc0-97d5-33156b711ba4",
		Name:         "Gurzigost",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.S82OldD001UpkeepSacrificeUnlessBottom("Gurzigost", 2),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}{G}, Discard a card: You may have this creature assign its combat damage this turn as though it weren't blocked.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
			Cost:    effects.Plus(effects.ManaCost("{G}{G}"), effects.DiscardACard()),
			Effect:  effects.S82OldD003AssignsAsThoughUnblockedUntilEOT("Gurzigost — assigns its combat damage as though it weren't blocked"),
		}},
	})
}
