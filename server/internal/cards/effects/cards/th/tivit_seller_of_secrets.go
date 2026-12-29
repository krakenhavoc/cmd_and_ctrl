package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tivit, Seller of Secrets — Legendary Creature — Sphinx Rogue
// {3}{W}{U}{B}, 6/6 (EDHREC rank 4475):
//
//	"Flying, ward {3}
//	 Council's dilemma — Whenever Tivit enters or deals combat damage to
//	 a player, starting with you, each player votes for evidence or
//	 bribery. For each evidence vote, investigate. For each bribery
//	 vote, create a Treasure token.
//	 While voting, you may vote an additional time. (The votes can be
//	 for different choices or for the same choice.)"
//
// One trigger with two conditions (Aerial Extortionist's), whose
// resolution is ADR 0146's vote (CR 701.38). Every ballot pays Tivit's
// controller: a Clue per evidence vote, a Treasure per bribery vote.
// The last line is the ExtraVote static (CR 701.38d), so Tivit's
// controller is offered a second ballot in every vote while Tivit is on
// the battlefield, its own included.
//
// A bot votes bribery for its own Tivit (mana now) and evidence for an
// opponent's (a Clue costs {2} more to use).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f4e0b557-4f80-4b7c-bfcc-6d4c468faf2e",
		Name:            "Tivit, Seller of Secrets",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		ExtraVote:       game.ExtraVoteYouMay,
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{3}"), "Tivit, Seller of Secrets — ward {3}"),
			{
				Watches:  []game.EventKind{game.EventETB, game.EventDealDamage},
				OwnEntry: true, // its entry half is its own alone (#9970)
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return effects.B26SelfEnteredOrDealtCombatDamageToPlayer(ev, source, g)
				},
				Key: "Tivit, Seller of Secrets — each player votes for evidence or bribery",
				Effect: effects.Do(effects.Vote{
					Question:      "Tivit, Seller of Secrets — vote for evidence or bribery",
					Words:         []string{"evidence", "bribery"},
					ForController: []int{1, 2},
					ForOpponents:  []int{1, 0},
					Then:          tivitVoted,
				}),
			},
		},
	})
}

var tivitVoted = effects.VoteResultThen("vote/tivit-seller-of-secrets", func(ctx *effects.Context, r game.VoteResult) error {
	ctx.RecordStep(tivitVotesRecord, nil, r.Votes(0), r.Votes(1))
	return tivitTokens.Run(ctx)
})

// tivitVotesRecord is the votes for evidence and for bribery.
const tivitVotesRecord = "tivit-seller-of-secrets/votes"

// tivitTokens is the Clues and then the Treasures: the Treasures wait for a
// prompt the Clues ask (a CR 616 order on tokens; CR 608.2c, #4155).
var tivitTokens = effects.RegisterThenSteps("then-steps/tivit-seller-of-secrets-tokens",
	effects.Instruction(func(ctx *effects.Context) error {
		if n := ctx.StepRecord(tivitVotesRecord).Ns[0]; n > 0 {
			return effects.Investigate{Player: ctx.Controller(), N: n}.Apply(ctx)
		}
		return nil
	}),
	effects.Instruction(func(ctx *effects.Context) error {
		if n := ctx.StepRecord(tivitVotesRecord).Ns[1]; n > 0 {
			return effects.CreateToken{Controller: ctx.Controller(), Template: effects.TreasureToken(), N: n}.Apply(ctx)
		}
		return nil
	}),
)
