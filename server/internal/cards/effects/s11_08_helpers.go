package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s11_08_helpers.go — S82 seam S11-08 (#6479): the target clauses The
// Gaming Explainer's −3 and The Ultimate Nightmare read.

// GamingExplainerSeatClauses is "for each player, up to one target nonland
// permanent that player controls without reminder text": one clause per
// seat counted from the caster in turn order (Cmdr2S38SeatClauses), each
// also refusing a permanent whose card has reminder text.
func GamingExplainerSeatClauses() *game.TargetSpec {
	var clauses []*game.TargetSpec
	for k := 0; k < game.MaxTableSeats; k++ {
		k := k
		clauses = append(clauses, TargetPermanent("up to one target nonland permanent without reminder text (player "+strconv.Itoa(k+1)+" from you)",
			Nonland(), WithoutReminderText(), func(g *game.Game, caster uuid.UUID, c game.Card) bool {
				return cmdr2S38SeatFrom(g, caster, k) == c.Controller
			}).WithCount(0, 1))
	}
	return Clauses(clauses[0], clauses[1:]...)
}

// UltimateNightmareTargets is "Y target creatures and Z target players or
// planeswalkers" with Y and Z the counts declared (VariableTargetCounts):
// two "any number" clauses, creatures first.
func UltimateNightmareTargets() *game.TargetSpec {
	walkers := TargetPlayerOrPlaneswalker()
	walkers.Label = "Z target players or planeswalkers"
	return Clauses(TargetCreature("Y target creatures").WithCount(0, 0), walkers.WithCount(0, 0))
}
