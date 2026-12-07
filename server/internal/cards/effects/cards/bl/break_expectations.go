package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Break Expectations — Sorcery {B} (Alchemy: Innistrad: Midnight Hunt, Arena; S82
// gap7 batch f209, #6479):
//
//	"Target player reveals all cards with mana value 2 or greater in their
//	 hand. You choose a card from among those cards. Exile that card. If a card
//	 was exiled this way, that player drafts a card from Break Expectations's
//	 spellbook and reveals it."
//
// The revealed-hand pick (ChooseFromRevealedHand, Brain Maggot's shape) over
// the cards with mana value 2 or greater, exiling the chosen card; with none
// chosen nothing more happens. "That player" drafts: they pick the card and own
// it (S7-18, spellbooks.go, DraftFromSpellbook{Player, Reveal}), and it is
// revealed as it is conjured into their hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4d778e20-2c68-4bdf-8a87-d210c66716d2",
		Name:         "Break Expectations",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ChooseFromRevealedHand{
				Player: effects.TargetedPlayer(ctx),
				Filter: effects.ManaValueGE(2),
				Label:  "card with mana value 2 or greater",
				Exile:  true,
				Then:   breakExpectationsDraft,
			}.Apply(ctx)
		},
	})
}

// breakExpectationsDraft is "If a card was exiled this way, that player drafts
// a card … and reveals it". An on-disk key: never renamed, never reused.
var breakExpectationsDraft = effects.RevealedPickThen("revealed-pick/break-expectations-draft",
	func(ctx *effects.Context, pick game.RevealedPick) error {
		if len(pick.Chosen) == 0 {
			return nil
		}
		return effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Break Expectations"), Player: pick.FromPlayer, Reveal: true}.Apply(ctx)
	})
