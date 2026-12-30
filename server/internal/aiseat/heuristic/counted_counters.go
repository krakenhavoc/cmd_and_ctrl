package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counted_counters.go is Config.PriceCountedCounters (#8447): +1/+1
// counters counted at resolution (TargetPurpose.CountersPerControlled).
//
// Will of the Sultai's "Put X +1/+1 counters on target creature, where X
// is the number of lands you control. It gains trample until end of turn."
// declares a lasting benefit with trample (#8434), so the bot no longer
// aims it at an opponent's creature. But no amount rode the wire, so the
// counters were priced as a floor: in judged89's seed 8909207 round 14,
// cut down, the bot on seven lands passed rather than put seven counters
// on its own Hakbal, as the trample until end of turn was all it saw.
//
// The entry now names the permanents it counts ("land"). With the switch
// on, a pick of a creature is priced by what that many counters add to its
// body (counterGain, as CounterBulletIsGift prices a printed count): a
// gain at the bot's own creature, doubled by its counter doublers, and the
// same gain as a loss at another player's. The rest of the entry (the
// trample) keeps its price beside it. The count is the bot's board now;
// lands the spell's own first mode returns are left out, so it is a floor.

// countedCountersValue is what entry e's counted counters on pick t are
// worth to the bot; 0 when e counts none or t is not a creature.
func (p *Policy) countedCountersValue(st *state, t targetRef, e *protocol.TargetPurposeView) float64 {
	if !p.cfg.PriceCountedCounters || e == nil || e.CountersPerControlled == "" || e.Lasting != targetBenefit || t.Kind == "player" {
		return 0
	}
	c := st.bf[t.ID]
	if c == nil || !isCreature(c) {
		return 0
	}
	n := st.typeCountOf(st.me, e.CountersPerControlled)
	if n <= 0 {
		return 0
	}
	if c.Controller == st.me {
		return st.counterGain(c, n*st.counterMultiplier())
	}
	return -st.counterGain(c, n)
}

// typeCountOf counts the permanents player controls with word (lowercase)
// among the card types or subtypes of their type line: "land", "elf".
func (st *state) typeCountOf(player, word string) int {
	n := 0
	for _, c := range st.bfCards() {
		if c == nil || c.Controller != player {
			continue
		}
		for _, w := range strings.Fields(strings.ToLower(c.TypeLine)) {
			if w == word {
				n++
				break
			}
		}
	}
	return n
}
