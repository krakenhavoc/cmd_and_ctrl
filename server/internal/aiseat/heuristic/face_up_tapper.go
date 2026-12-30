package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// face_up_tapper.go is #7644's Config.PriceFaceUpTapper: a creature whose
// "{T}: Turn target face-down attacking creature you control face up."
// (Kaust, Eyes of the Glade) is worth more at home than its attack, while
// a face-down creature of the bot's can attack and get through.
//
// The row declares no purpose, so it kept the flat ActivateBase. That is
// under InstantThreshold in every combat window, and there is no target in
// any other: the bot never used it, and attacked with Kaust for 2 damage.
//
// With the switch on:
//
//   - the activation is worth what a free turn-face-up prompt is
//     (faceUpWorth, free_face_up.go), less what the tap costs, and half of
//     it when the target is blocked, since the creature may die as it is
//     turned up;
//   - it waits for the declare blockers step, so the defender blocks a
//     2/2 with no name, and there it needs only PassThreshold: no later
//     window has a target;
//   - a face-down creature's attack that connects is worth that much more
//     while an untapped creature with the row is spare to turn it up;
//   - a creature with the row is charged for it when it attacks (homeJobs,
//     attack_home_jobs.go).
//
// The row's words are the signal, as they are for the prompt. They are
// matched whole: Skirk Alarmist sacrifices the creature at the end step,
// and Ixidor's row costs mana and may name any player's creature at any
// time, so neither is this trade, and both keep the price they had. An
// engine-backed test in aiseat fails if the wording drifts. What Kaust's
// other ability draws is not on the wire (its row says "draw a card", not
// when), so it is not counted.

// faceUpTapLabel is the whole text of the row this file prices.
const faceUpTapLabel = "{T}: Turn target face-down attacking creature you control face up."

// turnsAttackerUp reports whether row is that row.
func turnsAttackerUp(row *protocol.ActivatedAbilityView) bool {
	return row != nil && row.TapCost && strings.EqualFold(row.Label, faceUpTapLabel)
}

// blockedFaceUpShare is how much of the turn-up's worth is left when the
// target is blocked.
const blockedFaceUpShare = 0.5

// faceUpTapRow is c's row that turns a face-down attacker up, or nil.
func faceUpTapRow(c *protocol.CardView) *protocol.ActivatedAbilityView {
	if c == nil {
		return nil
	}
	for i := range c.ActivatedAbilities {
		if r := &c.ActivatedAbilities[i]; turnsAttackerUp(r) {
			return r
		}
	}
	return nil
}

// faceUpTappers counts the creatures in cards that can use the row now.
func (st *state) faceUpTappers(cards []*protocol.CardView) int {
	n := 0
	for _, c := range cards {
		if c.Controller == st.me && !c.Tapped && !c.ActivationSick() && faceUpTapRow(c) != nil {
			n++
		}
	}
	return n
}

// turnsUpToACreature reports whether c is the bot's face-down permanent
// with a creature's face. The view offers its controller a turn-face-up
// action for a face that can be turned up (a manifested instant has none,
// CR 701.40g), and a face with no mana cost is a land (Zoetic Cavern),
// which would leave combat.
func (st *state) turnsUpToACreature(c *protocol.CardView) bool {
	return c != nil && c.FaceDown && c.Controller == st.me && manaValue(c.ManaCost, 0) > 0 &&
		slices.ContainsFunc(c.SpecialActions, func(a protocol.SpecialActionView) bool { return a.Kind == "turn_face_up" })
}

// faceUpTapValue prices an activation of the row; ok is false for any
// other activation and with the switch off.
func (p *Policy) faceUpTapValue(st *state, src *protocol.CardView, cp activateParams) (float64, string, bool) {
	if !p.cfg.PriceFaceUpTapper || src == nil || src.Controller != st.me || len(cp.Targets) != 1 {
		return 0, "", false
	}
	if !turnsAttackerUp(rowAt(src, cp.AbilityIndex)) {
		return 0, "", false
	}
	c := st.bf[cp.Targets[0].ID]
	if !st.turnsUpToACreature(c) {
		return valueInResponse, "turn face up: not a creature underneath", true
	}
	v := p.faceUpWorth(st, c)
	if v > 0 && st.isBlocked(c) {
		v *= blockedFaceUpShare
	}
	return v - p.tapCreatureCost(st, src), "turn an attacker face up for free", true
}

// isBlocked reports whether a creature blocks c, alone or among others.
func (st *state) isBlocked(c *protocol.CardView) bool {
	for _, b := range st.bfCards() {
		if b.BlockingTarget == c.InstanceID || slices.Contains(b.BlockingTargets, c.InstanceID) {
			return true
		}
	}
	return false
}

// faceUpTapMove reports whether m is an activation faceUpTapValue prices.
func (p *Policy) faceUpTapMove(st *state, m legal.Move) bool {
	if !p.cfg.PriceFaceUpTapper || m.Kind != legal.KindActivate {
		return false
	}
	cp := decode[activateParams](m.Params)
	_, _, ok := p.faceUpTapValue(st, st.bf[cp.SourceCardID], cp)
	return ok
}

// faceUpTapWaits reports whether m waits for blocks to be declared.
func (p *Policy) faceUpTapWaits(st *state, m legal.Move) bool {
	return st.step == "declare_attackers" && p.faceUpTapMove(st, m)
}

// faceUpAttackers is the face-down creatures of the bot's already attacking.
func (st *state) faceUpAttackers() []*protocol.CardView {
	var out []*protocol.CardView
	for _, c := range st.bfCards() {
		if c.AttackingTarget != "" && st.turnsUpToACreature(c) {
			out = append(out, c)
		}
	}
	return out
}

// faceUpAttackGain is what the free turn-up adds to the face-down atk's
// attack at a player, whose price attackValue gave as reason: nothing when
// a block stops it, or when the attackers already declared have every
// untapped creature with the row busy.
func (p *Policy) faceUpAttackGain(st *state, atk *protocol.CardView, reason string) float64 {
	if !p.cfg.PriceFaceUpTapper || !st.turnsUpToACreature(atk) || !attackConnects(reason) {
		return 0
	}
	if st.faceUpTappers(homeBlockers(st)) <= len(st.faceUpAttackers()) {
		return 0
	}
	return max(p.faceUpWorth(st, atk)-tappedBlocker, 0)
}

// faceUpTapForgone is what the bot loses in turn-ups with only `without`
// at home instead of `home`: one creature with the row turns one face-down
// attacker up, one already attacking or one whose attack is worth making.
func (p *Policy) faceUpTapForgone(st *state, home, without []*protocol.CardView) float64 {
	if !p.cfg.PriceFaceUpTapper || !st.myTurn {
		return 0
	}
	had, left := st.faceUpTappers(home), st.faceUpTappers(without)
	if had == left {
		// Also what ends the recursion below: a face-down creature has no
		// such row, so its own keepValue stops here.
		return 0
	}
	var gains []float64
	for _, c := range st.faceUpAttackers() {
		gains = append(gains, max(p.faceUpWorth(st, c)-tappedBlocker, 0))
	}
	best := map[string]float64{}
	for _, m := range st.landChoices {
		if !plainAttack(m) {
			continue
		}
		ap := decode[attackParams](m.Params)
		atk, def := st.bf[ap.Attacker], st.evals[ap.Target]
		if def == nil || def.NoDamage || !st.turnsUpToACreature(atk) || atk.AttackingTarget != "" {
			continue
		}
		declared, power := declaredAgainst(st, ap.Target, p.cfg.FocusNeedsValue)
		v, reason := p.attackValue(st, atk, def, declared, power)
		if !attackConnects(reason) {
			continue
		}
		gain := max(p.faceUpWorth(st, atk)-tappedBlocker, 0)
		v += gain - float64(attackTaxValue(m))*p.cfg.AttackTaxPenalty - p.keepValue(st, homeBlockers(st), atk)
		if v > p.cfg.PassThreshold {
			best[ap.Attacker] = gain
		}
	}
	for _, g := range best {
		gains = append(gains, g)
	}
	slices.SortFunc(gains, func(a, b float64) int {
		switch {
		case a > b:
			return -1
		case a < b:
			return 1
		}
		return 0
	})
	total := 0.0
	for i := left; i < had && i < len(gains); i++ {
		total += gains[i]
	}
	return total
}
