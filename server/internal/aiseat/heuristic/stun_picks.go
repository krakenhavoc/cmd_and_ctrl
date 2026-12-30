package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stun_picks.go is #7099's Config.StunSkipsStunned: a trigger of the
// bot's own that taps and stuns its pick (Fear of Sleep Paralysis's
// eerie trigger) does nothing to an opposing creature that is already
// tapped with a stun counter on it. Such a creature will not untap at
// its next untap step anyway (CR 122.1d), and under Fear of Sleep
// Paralysis the counter never comes off. The label declares no purpose,
// so targetsValue priced the pick as removal of the whole creature, and
// the bot stunned Pawn of Ulamog a second time while Yuriko, the
// untapped Ninja commander, stayed free (judged-694b0452-2110-s0). The
// pick is now worth nothing.
//
// Under a stun lock of the bot's own (Fear's "Stun counters can't be
// removed from permanents your opponents control"), a stun keeps an
// opposing creature tapped for as long as the lock stays: removal in all
// but name, and a commander stays on the battlefield rather than going
// back to the command zone. So under the lock an opposing creature's
// stun is priced as removal without #2679's commander discount, and the
// bot locks Yuriko rather than a summoning-sick Morbid Opportunist.

// A stun on the bot's own creature (Config.StunSparesOwn, data55) taps it
// and costs it its next untap (CR 122.1d); the lock's "your opponents
// control" never keeps it there. With every opposing creature already
// stunned the pick is one of those, where a stun does nothing, and not
// the bot's own Aminatou (7700200 T10); with only its own creatures to
// pick, the bot names no target (decline_up_to.go, #7651). The loss is what tapping the creature
// stops, ownStunShare of its value, so a bigger creature is the worse pick.

// ownStunShare is the share of an own creature's value a stun on it costs.
const ownStunShare = 2 * tapAttackShare

// stunPickLabel reports whether a trigger label's effect is a tap or a
// stun of its target and nothing that removes or damages it.
func stunPickLabel(label string) bool {
	l := strings.ToLower(label)
	if !strings.Contains(l, "stun") {
		return false
	}
	for _, w := range []string{"damage", "destroy", "exile", "return", "sacrifice", "-1/-1", "gain control", "fight"} {
		if strings.Contains(l, w) {
			return false
		}
	}
	return true
}

// pickStunsOnly reports whether a pick_target answers a trigger of the
// bot's own that only taps or stuns its pick.
func (st *state) pickStunsOnly(cfg Config, ch *protocol.PendingChoiceView) bool {
	if !cfg.StunSkipsStunned || ch == nil || ch.PickTarget == nil || ch.PickTarget.Beneficial {
		return false
	}
	if src := st.bf[ch.Source]; src == nil || src.Controller != st.me {
		return false
	}
	// #7627 (stun_mode_bullet.go): or by its chosen bullet.
	return stunPickLabel(sharedKeyLabel(ch.SharedTargetKey)) || modeBulletStuns(cfg, ch)
}

// dropStunned removes the opposing creatures already tapped with a stun
// counter: a stun there does nothing.
func (st *state) dropStunned(targets []targetRef) []targetRef {
	var out []targetRef
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "player" && c != nil && c.Controller != st.me && c.Tapped && c.Counters["stun"] > 0 {
			continue
		}
		out = append(out, t)
	}
	return out
}

// ownStunLock reports whether the bot controls a permanent whose static
// row keeps stun counters on its opponents' permanents.
func (st *state) ownStunLock() bool {
	for _, c := range st.bfCards() {
		if c.Controller != st.me {
			continue
		}
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			if r.Kind == "static" && strings.Contains(strings.ToLower(r.Label), "stun counters can't be removed from permanents your opponents control") {
				return true
			}
		}
	}
	return false
}

// lockedStunValue prices stun picks under the bot's own stun lock: an
// opposing creature at its removal price with no commander discount,
// anything else as before.
func (st *state) lockedStunValue(cfg Config, targets []targetRef) float64 {
	var rest []targetRef
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || c.Controller == st.me || !isCreature(c) {
			rest = append(rest, t)
			continue
		}
		base := st.w.CreatureValue(c) + st.engineGrowth(cfg, c)
		v += base * cfg.RemovalConfidence * st.removalBoost(cfg, c)
	}
	return v + st.targetsValue(cfg, rest)
}

// splitOwnStuns removes the bot's own creatures from a stun pick and
// returns what stunning them loses.
func (st *state) splitOwnStuns(targets []targetRef, mine func(*protocol.CardView) bool) (rest []targetRef, loss float64) {
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind != "player" && c != nil && mine(c) && isCreature(c) {
			if !c.Tapped || c.Counters["stun"] == 0 {
				loss += ownStunShare * st.w.CreatureValue(c)
			}
			continue
		}
		rest = append(rest, t)
	}
	return rest, loss
}
