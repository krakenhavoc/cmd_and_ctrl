package heuristic

import (
	"regexp"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attach_pick.go — #7205: the host an Equipment's own trigger attaches it
// to ("When Embercleave enters, attach it to target creature you
// control."), priced as attach_host.go prices a first equip.
//
// The prompt is a pick among the bot's own creatures, and own_pick_gain.go
// priced it by the creature's body, with nothing for one whose power
// already meets every opponent's life ("one more point does nothing when
// it connects"). So the bigger the best attacker, the less it was worth:
// in judged-f00883cd-1647-s0 (seed 975811, round 10) Embercleave went on
// Thalia, a 2/1, over a 14/14 unblockable Aurelia, whose damage double
// strike doubles past any life the last opponent could gain in response.
//
// With Config.PriceAttachHosts the pick is worth OwnPermanentTarget plus
// ownPickTie of the grant's gain on that creature: the best host takes the
// whole tiebreak and each other one loses what it falls short by. The
// prices keep own_pick_gain.go's range, so nothing outside the pick moves.
// Once attackers are declared only a creature in the attack can use the
// grant this turn, so with one of the bot's attackers among the
// candidates, a creature at home gets no tiebreak at all.
//
// The rule reads only an attachment that is on none of the bot's creatures
// and whose static rows attach_host.go reads. Anything else keeps
// own_pick_gain.go's price.

// attachItRe is an attachment's own trigger that attaches it to a creature
// of its controller's, as the catalog labels the row.
var attachItRe = regexp.MustCompile(`(?i)\battach (?:it|this(?: equipment)?|this aura) to (?:up to one )?(?:another )?target creature(?: or [a-z]+)? you control`)

// attachPickTie is the gain the best host is given on ownPickTie's scale,
// its cap.
const attachPickTie = 10.0

// attachPickValue prices a pick of the creature an attachment's own
// trigger puts it on. ok is false when the prompt is not one.
func (p *Policy) attachPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceAttachHosts || ch == nil || ch.PickTarget == nil || ch.PickTarget.Harmful || len(targets) != 1 || !st.ownPickAllMine(ch) {
		return 0, false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me || !attachItRe.MatchString(st.ownPickText(ch)) {
		return 0, false
	}
	if h := st.attach.hostOf(src); h != nil && h.Controller == st.me && isCreature(h) {
		return 0, false
	}
	target := st.bf[targets[0].ID]
	g, ok := p.hostGrant(st, src)
	if !ok || target == nil || targets[0].Kind != "card" {
		return 0, false
	}
	hosts := st.ownHosts(ch.PickTarget.Cards, src.InstanceID)
	if st.attackersDeclared() {
		attacking := slices.DeleteFunc(slices.Clone(hosts), func(c *protocol.CardView) bool { return c.AttackingTarget == "" })
		if len(attacking) > 0 {
			if target.AttackingTarget == "" {
				return p.cfg.OwnPermanentTarget, true
			}
			hosts = attacking
		}
	}
	short := p.attachHostShortfall(st, g, target, hosts)
	// #7864: outside combat, on a host the move rule leaves it on.
	if row := equipRowOf(src); p.cfg.FirstEquipAtRest && row != nil && !st.attackersDeclared() {
		if s, ok := p.attachRestShortfall(st, src, row, g, target, hosts); ok {
			short = s
		}
	}
	return p.cfg.OwnPermanentTarget + ownPickTie(p.cfg, max(attachPickTie-short, 0)), true
}

// attackersDeclared reports the bot's own combat between its attack and
// the damage: its attackers are chosen and nothing more can join them.
func (st *state) attackersDeclared() bool {
	return st.myTurn && (st.step == "declare_attackers" || st.step == "declare_blockers" || st.step == "first_strike_damage")
}

// equipRowOf is src's equip row, nil when it has none.
func equipRowOf(src *protocol.CardView) *protocol.ActivatedAbilityView {
	for i := range src.ActivatedAbilities {
		if src.ActivatedAbilities[i].Equip {
			return &src.ActivatedAbilities[i]
		}
	}
	return nil
}
