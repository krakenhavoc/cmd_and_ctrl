package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Squirrel Farm — Enchantment {2}{G} (Unstable, S82 gap11 k015, #6479):
//
//	"{1}{G}: Reveal a card in your hand, covering the artist credit. Target
//	 opponent guesses the artist. If they guess wrong, create a 1/1 green
//	 Squirrel creature token."
//
// Owner answer Q32 (a): the revealed card is shown as a text-only card
// with no image and no artist (game.RevealCoveredForEffect, and the
// prompt's covered_card on the wire), and the opponent picks an artist
// from the S8-35 artist typeahead. As the ability resolves its controller
// picks a card in their hand and reveals it (CR 701.20a); the target
// opponent then guesses. The guess is right when the card's printing
// credits that artist (a credit naming two artists credits each of them,
// game.ArtBy); otherwise the controller creates the Squirrel. With no card
// in hand nothing is revealed, so there is no artist to guess and no
// guess to get wrong.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8673cc01-7d5d-41ee-aede-f21efc74216c",
		Name:         "Squirrel Farm",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{G}: Reveal a card in your hand, covering the artist credit. Target opponent guesses the artist. If they guess wrong, create a 1/1 green Squirrel creature token.",
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
			Cost:    effects.ManaCost("{1}{G}"),
			Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				p := ctx.PlayerByID(ctx.Controller())
				if p == nil || p.Hand == nil || p.Hand.Size() == 0 {
					return nil
				}
				if effects.FirstLegalTargetPlayer(ctx) == uuid.Nil {
					return nil
				}
				cands := make([]uuid.UUID, 0, p.Hand.Size())
				for _, c := range p.Hand.Cards {
					cands = append(cands, c.InstanceID)
				}
				ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
					Chooser:  ctx.Controller(),
					Source:   ctx.Source(),
					Question: "Squirrel Farm — reveal a card in your hand, covering the artist credit",
					Cards:    cands,
					Min:      1,
					Max:      1,
					LiveZone: game.ZoneHand,
					ThenKey:  squirrelFarmRevealed,
					Asked:    game.NewAskedItem(ctx.Item),
				})
				return nil
			},
		}},
	})
}

// squirrelFarmRevealed reveals the picked card with its credit covered and
// asks the target opponent for the artist. An on-disk key: never renamed,
// never reused.
var squirrelFarmRevealed = effects.AskedPick("choose-cards/squirrel-farm-reveal", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	id := r.Picked[0]
	opp := effects.FirstLegalTargetPlayer(ctx)
	if opp == uuid.Nil {
		return nil
	}
	if !ctx.Game.RevealCoveredForEffect(ctx.Controller(), ctx.Source(), id, "Squirrel Farm — reveal a card, covering the artist credit") {
		return nil
	}
	// The opponent is asked to guess (#6175's tally).
	effects.NotePileOrGuess(ctx)
	then := ctx.ItemTail(squirrelFarmGuessed)
	then.Carry = []uuid.UUID{id}
	ctx.Game.QueueWordPromptForEffect(game.WordPrompt{
		Chooser:    opp,
		Source:     ctx.Source(),
		Reason:     "Squirrel Farm — guess the artist of the revealed card",
		Vocabulary: game.WordVocabularyArtist,
		Covered:    id,
		Then:       then,
	})
	return nil
})

// squirrelFarmGuessed creates the Squirrel when the guess is wrong. An
// on-disk key: never renamed, never reused.
var squirrelFarmGuessed = effects.CardTail("then/squirrel-farm-guessed", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.Word == "" || len(o.Tail.Carry) == 0 {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(o.Tail.Carry[0])
	if ok && game.ArtBy(&c, o.Tail.Word) {
		return nil
	}
	return effects.CreateToken{
		Controller: ctx.Controller(),
		Template:   effects.TokenCard("1/1 green Squirrel"),
		N:          1,
	}.Apply(ctx)
})
