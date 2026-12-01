package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bronze Tablet — Artifact {6} (Antiquities, S82 OLD b886, #5640):
//
//	"Remove this card from your deck before playing if you're not playing for ante.
//	 This artifact enters tapped.
//	 {4}, {T}: Exile this artifact and target nontoken permanent an opponent owns. That player may pay
//	 10 life. If they do, put this card into its owner's graveyard. Otherwise, that player owns this
//	 card and you own the other exiled card."
//
// The deck-building line is about ante and is inert (#5724). The ability exiles the Tablet and the
// target together; the target's owner then answers the 10 life question. Paying puts the Tablet into
// its owner's graveyard; refusing, or not having the life (CR 119.4), swaps the owners of the two
// exiled cards (CR 108.3), which stay in exile.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a1ab033f-9605-4ca2-a98b-c0b2e1599609",
		Name:         "Bronze Tablet",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		Activated: []effects.ActivatedAbility{{
			Label: "{4}, {T}: Exile this artifact and target nontoken permanent an opponent owns. That player may pay 10 life. " +
				"If they do, put this card into its owner's graveyard. Otherwise, that player owns this card and you own the other exiled card.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{4}"), effects.TapCost()),
			Targets: effects.TargetPermanent("target nontoken permanent an opponent owns", effects.OldB886NontokenPermanentAnOpponentOwns()),
			Effect:  effects.OldB886BronzeTabletExile,
		}},
	})
}
