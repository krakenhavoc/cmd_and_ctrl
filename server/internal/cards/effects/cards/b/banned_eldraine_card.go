package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Banned Eldraine Card — {1} Sorcery (Unknown Event playtest):
//
//	"As an additional cost to play Banned Eldraine Card, pay {B}, {3}{R}{G},
//	 {3}{R}, {2}, {0}, or {1}{G}. It becomes a copy respectively of Cauldron
//	 Familiar, Escape to the Wilds, Fires of Invention, Lucky Clover, Mystic
//	 Sanctuary, Once Upon A Time for the rest of the game in all zones. (You
//	 can't choose Oko. Because let's be real, nobody wants to play against
//	 Oko again.)"
//
// Seam S11-02 (ADR 0238): the additional cost is an either/or cost of six
// mana branches (ADR 0100 §2), each naming the catalog card it makes the
// spell (AdditionalCost.BecomesForRestOfGame). As the spell becomes cast
// (CR 601.2i) it becomes that card with a cast-as record no move ends, so it
// resolves as that card (a creature, a land or an artifact enters the
// battlefield; a sorcery or instant does what it prints) and is that card in
// every zone for the rest of the game. The reminder text has no rules
// meaning.
//
// No simplifications.
func init() {
	branch := func(mana, key, oracle, name string) *game.AdditionalCost {
		b := effects.ManaAdditionalCost(mana).Keyed(key)
		b.Label = "Pay " + mana + " (" + name + ")"
		b.BecomesForRestOfGame = oracle
		return b
	}
	effects.Register(effects.Spec{
		OracleID:     "196becd7-6872-4955-8fce-75bf879e7585",
		Name:         "Banned Eldraine Card",
		Completeness: effects.CompletenessFull,
		AdditionalCost: effects.EitherCost(
			branch("{B}", "cauldron-familiar", "a7dc2e62-1c50-4ed7-b71f-2d782a447a5e", "Cauldron Familiar"),
			branch("{3}{R}{G}", "escape-to-the-wilds", "45a8c126-5396-4736-a37e-460a50706a98", "Escape to the Wilds"),
			branch("{3}{R}", "fires-of-invention", "27e27681-9221-4e64-8c78-e153a86bc6e0", "Fires of Invention"),
			branch("{2}", "lucky-clover", "370d67f6-8d43-46ca-ae6c-00799bb0bd0c", "Lucky Clover"),
			branch("{0}", "mystic-sanctuary", "17b60106-a4c7-410a-8ac3-ec8e74e29a7c", "Mystic Sanctuary"),
			branch("{1}{G}", "once-upon-a-time", "d00ade82-caab-43c6-9756-6e9e6edfc519", "Once Upon a Time"),
		),
	})
}
