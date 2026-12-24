package effects

import (
	"sort"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// option_harm.go — the Harm a punisher's branches declare (#7593): "lose
// N life unless you sacrifice a creature / discard a card", "exile this
// creature unless you pay 2 life". The question is an option pick, and a
// bot weighs its branches only when they carry prices:
// game.ChoiceOption.LifeCost for the life (or the damage), Harm for the
// rest, in cards. With no Harm on any branch the first option listed
// always won.
//
// A hint and nothing more: the engine never reads it. A branch that costs
// the chooser nothing ("let them draw a card") declares none. Read only
// what the chooser's own bot may see: the prompt goes to that seat, so
// the board and the size of their hand are fine, another player's hidden
// zone is not.

const (
	// HarmCard is one card from hand, and the least a hint can say: it is
	// also what a tapped creature or a permanent back in hand declares.
	HarmCard = 1
	// HarmPermanent is a creature or another permanent lost.
	HarmPermanent = 2
)

// SacrificeHarm is what giving up n of `candidates` costs their
// controller, who picks which: the n cheapest of them.
func SacrificeHarm(g *game.Game, candidates []uuid.UUID, n int) int {
	each := make([]int, 0, len(candidates))
	for _, id := range candidates {
		each = append(each, permanentHarm(g, id))
	}
	sort.Ints(each)
	total := 0
	for _, h := range each[:min(n, len(each))] {
		total += h
	}
	return total
}

// permanentHarm is HarmPermanent, or HarmCard for a token that is not a
// real body: a Treasure, a Clue, a 1/1 or a 2/2.
func permanentHarm(g *game.Game, id uuid.UUID) int {
	c, ok := g.LookupCardForEffect(id)
	if ok && c.IsToken() && (!c.IsCreature() || c.CurrentPower() <= 2) {
		return HarmCard
	}
	return HarmPermanent
}

// TapHarm is what tapping this creature costs its controller: nothing
// when it is tapped already.
func TapHarm(g *game.Game, id uuid.UUID) int {
	if c, ok := g.LookupCardForEffect(id); ok && c.Tapped {
		return 0
	}
	return HarmCard
}
