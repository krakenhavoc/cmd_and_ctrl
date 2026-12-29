package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// boast_eot.go is data164's boast bar: a boast activation the bot can
// still afford gets LeftoverThreshold once its turn's combat has blocks.
//
// A boast ability may be activated only in a turn its creature attacked,
// and only once that turn (CR 702.142a), so the activation the attack
// unlocked is lost when the turn ends, or as soon as the creature dies in
// the combat. Fearless Liberator's "Boast — {2}{R}: Create a 2/1 red
// Dwarf Berserker creature token." is priced at the flat ActivateBase
// (0.50), under InstantThreshold (1.50) in every combat window. In 52
// decision-logged games of data164's table 3 (seeds 16403000–051) it was
// offered in 35 windows of 5 games and taken in none: at seed 16403042
// turn 8 the Liberator was blocked by a Zombie and died with the boast's
// mana open and nothing else cast that turn.
//
// It is the premise of loyalty_eot.go (#6681): an activation the turn
// offers once and takes away at cleanup spends nothing the bot keeps when
// the mana is spare. So on the bot's own turn, with an empty stack, from
// the declare blockers step on (the attack and the blocks are known, and
// a creature blocked to death still has this window), a boast that costs
// only mana and taps, and leaves the mana for the biggest card the bot
// could still cast this turn, needs only LeftoverThreshold. Its main
// phases keep the normal bar, which PassThreshold already lets it clear.
// The bar rides on Config.LoyaltyInEndStep, the same use-or-lose switch,
// because the Config files are another lane's this round.

// boastPrefix is how the catalog labels a boast row (effects.Boast).
const boastPrefix = "Boast — "

// boastUseOrLose reports whether m is a boast activation that gets
// LeftoverThreshold in this window.
func (p *Policy) boastUseOrLose(st *state, m legal.Move) bool {
	if !p.cfg.LoyaltyInEndStep || m.Kind != legal.KindActivate || !st.myTurn {
		return false
	}
	switch st.step {
	case "declare_blockers", "combat_damage", "end_combat", "end":
	default:
		return false
	}
	if len(st.view.Stack.Cards) > 0 || len(st.view.StackItems) > 0 {
		return false
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !strings.HasPrefix(row.Label, boastPrefix) || row.BoastBlocked != "" {
		return false
	}
	return p.costsOnlyManaAndTaps(st, m) && st.manaToSpare(m)
}
