package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Felothar, Rights and Wrongs — Legendary Creature — Human Warrior
// {3}{W}{B}{G}, 5/5 (Unknown Event playtest, gap7 f046, #6479):
//
//	"Menace, trample, lifelink
//	 Will of the council — At the beginning of combat on your turn, starting
//	 with you, each player votes for war or peace. For each war vote, put a
//	 +1/+1 counter on Felothar. For each peace vote, you draw a card and lose
//	 1 life. Felothar attacks a player who voted for war this turn each
//	 combat if able."
//
// A will of the council vote (CR 701.38) carried with the Felothar that
// started it (VoteForThisCreature: one that has left gets nothing, CR 400.7).
// Each war ballot is a counter on it, each peace ballot a draw and a life
// loss for the vote's controller. The last sentence is an attack
// requirement (CR 508.1d) until end of turn, obeyed by attacking any one of
// the players who voted war (AttackAPlayerAmongIfAbleMod); with no war vote
// it asks nothing. A war voter who has left the game cannot be attacked, so
// the requirement can't be met by them and binds nothing more.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e8b5ea7d-d54e-4edb-8362-c4b18f20eb27",
		Name:            "Felothar, Rights and Wrongs",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace", "trample", "lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat("Felothar, Rights and Wrongs — starting with you, each player votes for war or peace",
				effects.VoteForThisCreature(effects.Vote{
					Question:      "Felothar, Rights and Wrongs — vote for war or peace",
					Words:         []string{"war", "peace"},
					ForController: []int{1, 2},
					ForOpponents:  []int{0, 1},
					Then:          felotharVoted,
				})),
		},
	})
}

// felotharVoted is the vote's result: counters for war, cards and life for
// peace, and the attack requirement toward the war voters. An on-disk key:
// never renamed, never reused.
var felotharVoted = effects.VoteResultThen("vote/felothar-rights-and-wrongs", func(ctx *effects.Context, r game.VoteResult) error {
	self := effects.VotedCreature(r)
	if n := r.Votes(0); n > 0 && self != uuid.Nil {
		if err := ctx.Game.AddCounterForEffect(self, game.CounterPlusOne, n); err != nil {
			return err
		}
	}
	if n := r.Votes(1); n > 0 {
		if err := (effects.DrawCards{N: n}).Apply(ctx); err != nil {
			return err
		}
		if err := effects.YouLoseLife(n).Apply(ctx); err != nil {
			return err
		}
	}
	if self == uuid.Nil {
		return nil
	}
	var war []uuid.UUID
	for _, b := range r.Ballots {
		if b.Option != 0 {
			continue
		}
		seen := false
		for _, id := range war {
			seen = seen || id == b.Voter
		}
		if !seen {
			war = append(war, b.Voter)
		}
	}
	if len(war) == 0 {
		return nil
	}
	return effects.ScopedEffectFor{
		Target:   self,
		Mods:     []game.Mod{game.AttackAPlayerAmongIfAbleMod(war...)},
		Duration: effects.DurationUntilEndOfTurn(ctx),
		Label:    "Felothar, Rights and Wrongs — attacks a player who voted for war this turn each combat if able",
	}.Apply(ctx)
})
