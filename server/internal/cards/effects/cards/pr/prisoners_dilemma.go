package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Prisoner's Dilemma — Sorcery {3}{R}{R} (Murders at Karlov Manor
// Commander):
//
//	"Each opponent secretly chooses silence or snitch, then the choices
//	 are revealed. If each opponent chose silence, Prisoner's Dilemma deals
//	 4 damage to each of them. If each opponent chose snitch, Prisoner's
//	 Dilemma deals 8 damage to each of them. Otherwise, Prisoner's Dilemma
//	 deals 12 damage to each opponent who chose silence.
//	 Flashback {5}{R}{R}"
//
// The secret-council machinery with the vote rules off (a choice, not a
// vote): one hidden prompt per opponent, nothing shown to anyone else
// until the last is in, then one reveal. Only opponents choose, and only
// opponents still in the game at resolution are asked.
//
// The bot hints depend on how many are asked (#9183). With two or more,
// snitch is what an opponent wants: it is never the 12. A lone opponent
// can't disagree with anyone, so the choice is only 4 or 8, and the
// hints swap: silence for them, snitch for the caster.
//
// Opponents who are all on one team choose as one side (#9966): all
// silence costs the team 4 each, the least of any outcome, and at a
// Two-Headed Giant table, where the team shares one life total (CR
// 810.9), one snitch costs it 12 and two cost it 16. The hints swap
// there too.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "fecbbc79-2f74-46b3-a049-45736f904f58",
		Name:             "Prisoner's Dilemma",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{DamageEachOpponent: 4},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{5}{R}{R}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			opponents := ctx.Opponents()
			if len(opponents) == 0 {
				return nil
			}
			forController, forOpponents := []int{1, 0}, []int{0, 1}
			if len(opponents) == 1 || oneTeam(ctx.Game, opponents) {
				forController, forOpponents = forOpponents, forController
			}
			return effects.Vote{
				Question:      "Prisoner's Dilemma — secretly choose silence or snitch",
				Words:         []string{"silence", "snitch"},
				Voters:        opponents,
				Choice:        true,
				Secret:        true,
				ForController: forController,
				ForOpponents:  forOpponents,
				Then:          prisonersDilemmaChosen,
			}.Apply(ctx)
		},
	})
}

var prisonersDilemmaChosen = effects.VoteResultThen("vote/prisoners-dilemma", func(ctx *effects.Context, r game.VoteResult) error {
	silent, snitches := r.VotersFor(0), r.VotersFor(1)
	var victims []uuid.UUID
	amount := 0
	switch {
	case len(snitches) == 0:
		// Each opponent chose silence (vacuously so with no opponents).
		victims, amount = silent, 4
	case len(silent) == 0:
		victims, amount = snitches, 8
	default:
		victims, amount = silent, 12
	}
	for _, p := range victims {
		if err := ctx.Game.DealDamageToPlayerForEffect(ctx.Source(), p, amount); err != nil {
			return err
		}
	}
	return nil
})

// oneTeam reports whether every player in ids is a teammate of the first
// (CR 102.3): false at a table without teams, or for fewer than two.
func oneTeam(g *game.Game, ids []uuid.UUID) bool {
	if len(ids) < 2 {
		return false
	}
	for _, id := range ids[1:] {
		if !g.AreTeammates(ids[0], id) {
			return false
		}
	}
	return true
}
