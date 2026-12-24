package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// entry_attack.go is Config.PriceEntryAttacks (#7552): "what does it
// attack?", asked for a creature put onto the battlefield attacking
// (CR 508.4), is priced as the attack it is.
//
// Arthur, Marigold Knight puts a creature from the top six in attacking,
// and its question was an option_pick no rule read, so every answer scored
// 0 and the first listed opponent was attacked: 3 of 3 in data53, once
// into an untapped 13/13 and 9/8 with another seat open. The prompt now
// says what it asks (control_purpose "attack"), names each defender, and
// shows its chooser the attacker as its subject. entry_attack_target, the
// same question asked as the creature enters (Kira Nerys), went to the
// opponent with the least life whatever could block there; it is priced
// the same way.
//
// A seat is worth what decideAttack's rules make an attack there worth:
// attackValueOf with the defender's best block, a kill the attackers already
// sent do not make alone, the crown and the hit triggers. Among seats that
// answer it equally badly the one closest to dying wins (entryLifeValue). A
// seat the attackers already sent kill anyway wants no more. A planeswalker is
// worth walkerAttackValue. Nothing is charged for tax or for leaving home:
// the creature is attacking whichever is chosen. With the attacker not on the
// wire, the least life decides, as it did.

// controlForAttack is game.ControlForAttack on the wire.
const controlForAttack = "attack"

// entryAttackValue scores one defender of a "what does it attack?" prompt.
// ok is false when the prompt is not one, or the switch is off.
func (p *Policy) entryAttackValue(st *state, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !p.cfg.PriceEntryAttacks || ch == nil || index == nil || *index < 0 || *index >= len(ch.PickOptions) ||
		(ch.Kind != choiceEntryAttackTarget && ch.ControlPurpose != controlForAttack) {
		return 0, "", false
	}
	if ch.Subject == nil {
		v, why := st.entryAttackTargetValue(ch, index)
		return v, why, true
	}
	opt := ch.PickOptions[*index]
	// The first offered defender, the one the bot's attack is already
	// pointed at where the card orders them so, wins a tie.
	tie := -float64(*index) / 1000
	atk := *ch.Subject
	atk.Controller = st.me // another player's card enters under the bot's control
	atk.AttackingTarget = ""

	if opt.Player == "" {
		if len(opt.Cards) != 1 {
			return tie - 1000, "entry attack: " + opt.Label, true
		}
		w := st.bf[opt.Cards[0].InstanceID]
		v, why, ok := p.walkerAttackValue(st, &atk, w)
		if !ok {
			// A battle, or a permanent the view no longer shows.
			return tie - 1000, "entry attack: " + opt.Label, true
		}
		return v + tie, "entry " + why, true
	}

	def := st.evals[opt.Player]
	if def == nil || def.Eliminated || def.NoDamage || opt.Player == st.me {
		return tie - 1000, "entry attack: " + opt.Label, true
	}
	kills, dead := p.entryAttackKills(st, &atk, def)
	if dead {
		return tie - 500, "entry attack: " + opt.Label + " is already dying", true
	}
	declared, declaredPower := declaredAgainst(st, def.ID, p.cfg.FocusNeedsValue)
	// attackValueOf, not attackValue: a creature put in attacking was never
	// declared, so its own attack trigger and an attack ping do not fire.
	defenders, _ := p.ownSweep(st, def.ID, st.attackingSeat(def.ID), nil)
	v, reason := p.attackValueOf(st, &atk, def, defenders, declared, declaredPower)
	if kills && reason != "lethal, unblockable" {
		v += p.cfg.LethalBonus
		reason = "completes a kill"
	}
	crown, _ := p.crownStealValue(st, &atk, def, reason)
	v += crown + p.hitTriggerValue(st, &atk, reason) + p.entryLifeValue(def, declaredPower)
	return v + tie, "entry attack: " + reason + " (" + opt.Label + ")", true
}

// entryLifeValue is how close def is to dying once the power already sent at
// it lands, as a share of FocusBonus: nothing at the starting life or above.
// It takes the focus seat's place, and stays under what a creature lost to a
// block costs.
func (p *Policy) entryLifeValue(def *SeatEval, sent int) float64 {
	if def.CantLoseLife {
		return 0
	}
	left := min(max(def.Life-sent, 0), StartingLife)
	return p.cfg.FocusBonus * float64(StartingLife-left) / float64(StartingLife)
}

// entryAttackKills reports whether the attackers already sent at def kill it
// with atk beside them, whatever its untapped creatures block, and do not
// without it (kills), or do without it (dead).
func (p *Policy) entryAttackKills(st *state, atk *protocol.CardView, def *SeatEval) (kills, dead bool) {
	if def.CantLoseLife {
		return false, false
	}
	blockers := defenderBlockers(st, def.ID)
	sent := st.attackingSeat(def.ID)
	if len(sent) > 0 && lethalCombat(st, def.ID, sent, blockers) >= def.Life {
		return false, true
	}
	all := append(append([]*protocol.CardView(nil), sent...), atk)
	return lethalCombat(st, def.ID, all, blockers) >= def.Life, false
}
