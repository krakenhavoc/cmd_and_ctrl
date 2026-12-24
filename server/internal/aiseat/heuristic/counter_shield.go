package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_shield.go is #7629's Config.CounterOpposingShields: countering the
// spell that saves an opposing permanent from a spell of the bot's own is
// worth that permanent.
//
// An opponent answered the bot's Mystic Confluence with Eldritch Immunity on
// Ulalek, Fused Atrocity, one of its two picks, and the bot held Negate and
// Absorb (judged-8f8ac39a-1745-s0). counter_threat.go priced the Immunity as
// any one-mana spell aimed at nobody of the bot's, 0.3 of a point, though it
// takes a removal the bot had already paid for.
//
// The counter keeps the bot's own spell doing its work, so it is a counter
// war as one at the bot's own counterspell is, and never held for a bigger
// threat (keepsCounter).

// shieldedPickValue is what the opposing permanents that stack item it saves
// from the bot's own spells are worth to remove.
func (st *state) shieldedPickValue(cfg Config, it *protocol.StackItemView) float64 {
	if !cfg.CounterOpposingShields {
		return 0
	}
	var v float64
	for _, ref := range it.Targets {
		c := st.bf[ref.ID]
		if c == nil || c.Controller == st.me || !st.itemShields(it, ref.ID) || !st.ownSpellAt(ref.ID) {
			continue
		}
		v += st.cardTargetValue(cfg, ref.ID)
	}
	return v
}
