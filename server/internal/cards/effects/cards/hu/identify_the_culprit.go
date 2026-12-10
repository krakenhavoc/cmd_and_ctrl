package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Identify the Culprit — Sorcery {W} (Unknown Event, S8-21):
//
//	"Secretly choose a creature target opponent controls. Then, that
//	 player guesses which creature it is. Reveal the chosen creature. If
//	 they guessed incorrectly, exile the creature you chose. Otherwise,
//	 return Identify the Culprit to its owner's hand and you can't cast it
//	 again this turn."
//
// A secret choice round (game/secret_choice_round.go) over the creatures
// the target opponent controls as the spell resolves: the caster's pick
// first, then the opponent's guess from the same list, made without
// seeing the pick; both are revealed together. A wrong guess exiles the
// chosen creature (if it is still on the battlefield). A right guess
// sends the spell to its owner's hand as it finishes resolving (the
// resolving spell's own exit, so a copy goes nowhere, CR 707.10a) and
// bans the caster from casting that card for the rest of the turn
// (game.CastBanThisCard, S8-21). With no creature to choose, nothing is
// chosen or guessed and nothing else happens.
//
// A bot hides its least obvious creature (no hint: the list is the
// opponent's own board) and guesses the first.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9b7d76c6-82a1-4c4a-96ed-ee47f0859c10",
		Name:         "Identify the Culprit",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			opp := uuid.Nil
			for _, t := range ctx.LegalTargets() {
				if t.Kind == game.TargetPlayer {
					opp = t.ID
				}
			}
			if opp == uuid.Nil {
				return nil
			}
			var ids []uuid.UUID
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if c.Controller == opp && c.IsCreature() {
					ids = append(ids, c.InstanceID)
				}
			}
			if len(ids) == 0 {
				return nil
			}
			effects.NotePileOrGuess(ctx)
			return effects.SecretChoices{
				Question: "Identify the Culprit",
				Options:  effects.VoteForPermanents(ctx.Game, ids),
				Asks: []game.VoteAsk{
					{Voter: ctx.Controller(), Question: "Identify the Culprit — secretly choose a creature"},
					// S11-15: a guess about ask 0, shown to a guesser who
					// chooses the outcome (The Fact Checker).
					{Voter: opp, Question: "Identify the Culprit — guess which of your creatures was chosen (a wrong guess exiles it)", GuessAbout: []int{0}},
				},
				Then:  identifyTheCulpritRevealed,
				Carry: []uuid.UUID{opp},
			}.Apply(ctx)
		},
	})
}

// identifyTheCulpritRevealed settles the guess. An on-disk key.
var identifyTheCulpritRevealed = effects.VoteResultThen("secret/identify-the-culprit", func(ctx *effects.Context, r game.VoteResult) error {
	chosen, ok := r.AnswerTo(0)
	if !ok {
		return nil
	}
	culprit := effects.VotedPermanent(r, chosen.Option)
	guess, guessed := r.AnswerTo(1)
	if guessed && len(r.Carry) > 0 && guess.Voter == r.Carry[0] && guess.Option == chosen.Option {
		spell := ctx.Source()
		if ctx.Game.ReturnResolvingSpellToHandForEffect(spell) {
			ctx.Game.GrantCastBanForEffect(ctx.Controller(),
				game.CastBanRule{Kind: game.CastBanThisCard, Card: spell.String()},
				"Identify the Culprit — you can't cast it again this turn", spell, ctx.Game.UntilEndOfTurnDuration())
		}
		return nil
	}
	if culprit == uuid.Nil || !effects.OnBattlefield(ctx.Game, culprit) {
		return nil
	}
	return ctx.Game.ExileCardForEffect(culprit)
})
