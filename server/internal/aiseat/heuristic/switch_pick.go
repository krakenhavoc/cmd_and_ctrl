package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// switch_pick.go is Config.PriceSwitchPicks (#7295): "switch the power
// and toughness of … target creature(s) until end of turn" (Inversion
// Behemoth, Twisted Image, About Face). The engine declares the pick
// neither Harmful nor Beneficial, so each of the bot's own creatures took
// the flat OwnPermanentTarget and the answer naming the most of them
// won: #3615's judged29 saw Inversion Behemoth switch its own
// summoning-sick Ulalek (2/5) and itself (2/9), leaving them 5/2 and 9/2
// in front of three opponents with nothing gained.
//
// With the switch on, each creature in the answer is priced by what the
// switch does to it:
//   - the bot's own creature that can still attack this turn and whose
//     toughness is above its power gains the difference in power, at
//     switchPowerGain each (capped at OwnPermanentTarget's tenfold);
//   - one whose new toughness (its power) is not above the damage marked
//     on it dies, and costs what losing it costs;
//   - any other own creature costs switchIdleCost: it gains nothing and
//     is left easier to kill;
//   - an opponent's creature the switch kills keeps its removal price
//     (targetsValue), and one it does not kill is worth nothing.
//
// Off, the arena's `heuristic-switchpickflat`, the pick keeps the flat
// prices.
//
// #10014 (Config.SwitchReadsPending): two Inversion Behemoths' triggers
// both switched the same Behemoth, so it attacked as a 2/9 and the other
// was never switched (judged131, seed 13110400, rounds 5–7). A trigger's
// targets are chosen as it is put on the stack (CR 603.3d), and the
// pick read each creature's printed P/T. With the switch on, a creature
// that an odd number of the bot's own switches on the stack or in the
// pending batch already target is priced as already switched: switching
// it again gives back what the first switch gained.
//
// Config.SwitchReadsBlockers, from the same replay: with both Behemoths
// switched to 9/2, both attacked into 2-power blockers (Stella Lee and a
// Walking Ballista) and died. A switch that leaves the bot's creature
// with toughness an untapped opposing creature that could block it has
// the power to meet (or with deathtouch) gains nothing: it is priced as
// any other idle switch.

// switchPowerGain is what one point of power gained for this turn's
// attack is worth: a fraction of a card, like a pump's.
const switchPowerGain = 0.25

// switchIdleCost is what switching an own creature that gains nothing
// costs: it is left with less toughness until end of turn.
const switchIdleCost = 0.2

// isSwitchPick reports whether ch picks targets for a power and
// toughness switch.
func (st *state) isSwitchPick(ch *protocol.PendingChoiceView) bool {
	if ch == nil || ch.PickTarget == nil {
		return false
	}
	return switchText(st.ownPickText(ch))
}

// switchPickValue prices one answer to a switch pick. The second return
// is false when the rule has no opinion.
func (p *Policy) switchPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceSwitchPicks || !st.isSwitchPick(ch) {
		return 0, false
	}
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil || !isCreature(c) {
			v += st.targetsValue(p.cfg, []targetRef{t})
			continue
		}
		// #10014: an odd number of the bot's own switches already
		// pending at c leaves it switched, so this one switches it back.
		pw, tg, undo := c.Power, c.Toughness, false
		if p.cfg.SwitchReadsPending && st.ownSwitchesAt(c.InstanceID)%2 == 1 {
			pw, tg, undo = c.Toughness, c.Power, true
		}
		dies := pw <= c.DamageMarked
		if c.Controller == st.me {
			switch {
			case dies:
				v -= st.permanentValue(c)
			case tg > pw && st.switchAttackLeft(c) && !(p.cfg.SwitchReadsBlockers && st.switchBlockKills(c, pw)):
				v += switchPowerGain * float64(min(tg-pw, 10))
			case undo && pw > tg && st.switchAttackLeft(c):
				// It gives back the power the first switch gained.
				v -= switchPowerGain * float64(min(pw-tg, 10))
			default:
				v -= switchIdleCost
			}
			continue
		}
		if dies {
			v += st.targetsValue(p.cfg, []targetRef{t})
		}
	}
	return v, true
}

// switchAttackLeft reports whether c, the bot's own creature, can still
// be declared as an attacker this turn.
func (st *state) switchAttackLeft(c *protocol.CardView) bool {
	if !st.myTurn || c.Tapped || sickToAttack(c) || hasKeyword(c, "defender") {
		return false
	}
	switch st.step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
		return true
	}
	return false
}

// ownSwitchesAt is how many items the bot controls, on the stack or
// announced in the pending batch, switch the power and toughness of
// permanent id.
func (st *state) ownSwitchesAt(id string) int {
	n := 0
	for _, items := range [][]protocol.StackItemView{st.view.StackItems, st.view.PendingTriggers} {
		for i := range items {
			it := &items[i]
			if it.Controller != st.me || !switchText(it.Label+" "+it.AbilityText) {
				continue
			}
			for _, ref := range it.Targets {
				if ref.Kind == "card" && ref.ID == id {
					n++
				}
			}
		}
	}
	return n
}

// switchText reports whether text switches power and toughness.
func switchText(text string) bool {
	t := strings.ToLower(text)
	return strings.Contains(t, "switch") && strings.Contains(t, "power and toughness")
}

// switchBlockKills reports whether an untapped opposing creature that
// could block c deals c lethal damage once c's toughness is tough: its
// power is at least that, or it has deathtouch.
func (st *state) switchBlockKills(c *protocol.CardView, tough int) bool {
	for i := range st.view.Battlefield.Cards {
		b := &st.view.Battlefield.Cards[i]
		if b.Controller == st.me || b.Tapped || !isCreature(b) || !couldBlock(st, b.Controller, c, b) {
			continue
		}
		if combatPower(b) >= tough-c.DamageMarked || (hasKeyword(b, "deathtouch") && combatPower(b) > 0) {
			return true
		}
	}
	return false
}
