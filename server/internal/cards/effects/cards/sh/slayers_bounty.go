package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Slayer's Bounty — Legendary Artifact — Clue {W} (Alchemy: Innistrad,
// Arena; S82 gap7 batch f210, #6479):
//
//	"When Slayer's Bounty enters the battlefield, look at the creature
//	 cards in target opponent's hand.
//	 Whenever you sacrifice Slayer's Bounty or another Clue, draft a card
//	 from Slayer's Bounty's spellbook.
//	 {2}, Sacrifice Slayer's Bounty: Draw a card."
//
// The look is a look, not a reveal (CR 701.20): only the controller learns
// the opponent's creature cards (game.LookAtHandCardsForEffect). The
// sacrifice trigger reads the event before the Clue leaves (EventSacrifice),
// so its own sacrifice and any other Clue's count; the draft is the S7-18
// seam (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8936390b-fd33-4ef0-a044-fd1bbcce82c7",
		Name:         "Slayer's Bounty",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Slayer's Bounty — look at the creature cards in target opponent's hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					opp := effects.OpponentTarget(ctx)
					if opp == uuid.Nil {
						return nil
					}
					g.LookAtHandCardsForEffect(item.Controller, opp, effects.HandCardsMatching(g, opp, effects.Creature()))
					return nil
				}), effects.TargetPlayer("target opponent", effects.Opponent())),
			effects.On(game.EventSacrifice, func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
				if ev.Kind == game.EventSacrifice && ev.Actor == source.Controller && ev.CardID == source.InstanceID {
					return true
				}
				return effects.LonisYouSacrificedAClue(ev, source, ch, g)
			}, "Slayer's Bounty — draft a card from Slayer's Bounty's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Slayer's Bounty")})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Sacrifice Slayer's Bounty: Draw a card.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.SacrificeThis()),
			Effect:  effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}
