package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Life at Stake — Instant {B} (Unknown Event playtest, gap7 f062, #6479):
//
//	"You and target creature's controller each secretly choose a number 0 or
//	 greater. Then, reveal the chosen numbers. If your number was highest or tied
//	 for the highest, exile that creature. Each player who chose the highest
//	 number loses that much life."
//
// A secret choice round like Wheel of Misfortune's with two asks, you first and
// then the creature's controller (one ask when you control it, since one player
// chooses once); nobody sees the other's number until both are in. The creature
// is the spell's target, carried through the round and exiled only while it is
// still the legal target; each player who named the highest number loses that much
// life (life loss, not damage; none for 0), you included. The reveal is all at
// once, so a tie for the highest costs every tied player.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ab493514-adec-4704-8db0-53863cd590fe",
		Name:         "Life at Stake",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := effects.FirstLegalTarget(ctx)
			if !ok || t.Kind != game.TargetCard {
				return nil
			}
			creature, ok := ctx.Game.LookupCardForEffect(t.ID)
			if !ok {
				return nil
			}
			players := []uuid.UUID{ctx.Controller()}
			if creature.Controller != ctx.Controller() {
				players = append(players, creature.Controller)
			}
			var asks []game.VoteAsk
			for _, p := range players {
				asks = append(asks, game.VoteAsk{
					Voter:    p,
					Question: "Life at Stake — secretly choose a number 0 or greater (the highest is exiled with and loses that much life)",
					Number:   &game.VoteNumber{Min: 0, NoMax: true, SelfDamage: true},
				})
			}
			return effects.SecretChoices{
				Question: "Life at Stake — secretly choose a number 0 or greater",
				Asks:     asks,
				Then:     lifeAtStakeRevealed,
				Carry:    []uuid.UUID{t.ID},
			}.Apply(ctx)
		},
	})
}

// lifeAtStakeRevealed finds the highest number, exiles the creature if the
// caster's number was among the highest, and has each player who named the
// highest lose that much life. An on-disk key.
var lifeAtStakeRevealed = effects.VoteResultThen("secret/life-at-stake", func(ctx *effects.Context, r game.VoteResult) error {
	hi := -1
	for _, b := range r.Ballots {
		if b.Option == game.VoteNumberIndex && effects.VoterStillIn(ctx.Game, b.Voter) && b.Number > hi {
			hi = b.Number
		}
	}
	if hi < 0 {
		return nil
	}
	youHigh := false
	for _, b := range r.Ballots {
		if b.Option == game.VoteNumberIndex && b.Voter == ctx.Controller() && b.Number == hi {
			youHigh = true
		}
	}
	// The two instructions do not depend on each other. The life is lost first so
	// that the exile, which may stop on a replacement prompt, holds nothing back.
	if hi > 0 {
		for _, b := range r.Ballots {
			if b.Option != game.VoteNumberIndex || b.Number != hi || !effects.VoterStillIn(ctx.Game, b.Voter) {
				continue
			}
			if err := ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), b.Voter, -hi); err != nil {
				return err
			}
		}
	}
	if youHigh && len(r.Carry) == 1 {
		return (effects.ExileTarget{Target: r.Carry[0]}).Apply(ctx)
	}
	return nil
})
