package heuristic

import (
	"regexp"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_x_hit.go is Config.PriceTapXHits (#7365, judged35): Myr
// Battlesphere's attack trigger, "you may tap X untapped Myr you control.
// If you do, this creature gets +X/+0 until end of turn and deals X
// damage to the player or planeswalker it's attacking."
//
// The engine asks it as a choose_cards prompt whose question is "<card> —
// tap X untapped <subtype> you control" and whose rows declare nothing,
// so every answer had the flat 0.50 and the enumerator's first one,
// "choose nothing", won: the bot tapped none of its four Myr while
// Battlesphere swung, giving up 4 damage and +4/+0, though the Myr could
// not block the opponent's fliers (judged-6eddd497-3018-s0, golgari-
// reanimator at 58 life). Battle Myrsphere asks the same question of its
// battles. Both cards pay the same: each tapped permanent is a point of
// damage to what the attacker attacks and a point of its power.
//
// Each named permanent is priced at two points of DamageToOpponent (the
// damage, and the power, which connects when the attacker is not
// blocked) less what tapping it costs (tapCreatureCost: the blocker it
// is not on the opponents' turns). Naming nothing is 0. Off, as the
// arena's `heuristic-tapxflat`, the prompt keeps the flat price.

var tapXHitRe = regexp.MustCompile(`(?i)— tap X untapped \S+ you control$`)

// tapXHitValue prices a tap-X-for-damage pick. ok is false when the
// prompt is not one.
func (p *Policy) tapXHitValue(st *state, ch *protocol.PendingChoiceView, named []string, lookup func(string) *protocol.CardView) (float64, bool) {
	if !p.cfg.PriceTapXHits || ch == nil || !tapXHitRe.MatchString(ch.Reason) {
		return 0, false
	}
	var v float64
	for _, id := range named {
		v += 2 * p.cfg.DamageToOpponent
		if c := lookup(id); c != nil && isCreature(c) {
			v -= p.tapCreatureCost(st, c)
		}
	}
	return v, true
}
