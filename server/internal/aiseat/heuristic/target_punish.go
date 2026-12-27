package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// target_punish.go is Config.PriceTargetPunishers (#9045): a move is
// charged the life its targets' own "becomes the target" triggers take
// from the bot.
//
// Giggling Skitterspike: "Whenever this creature attacks, blocks, or
// becomes the target of a spell, it deals damage equal to its power to each
// opponent." In judged111's seed 11110303, round 10, the bot on 8 life cast
// Cryptic Command with a bounce at a 6/6 Skitterspike (+14.54). The trigger
// took 6, and the crack-back killed the bot. Nothing priced the damage.
//
// Such a row now declares `target_punish`: how much, who takes it, whose
// becoming a target fires it, and whether an ability or its own controller
// can. With the switch, every row on the battlefield that a cast, an
// activation or a trigger's pick would fire charges the move its life at
// LifeCostValue, once for each target that fires it. The trigger goes on
// the stack above the spell or ability and resolves first, so a move whose
// charge is all the bot's life is refused whatever it would have done.
//
// Livewire Lash's damage goes to a target its controller picks; it is
// charged when that is an opponent, as cast_punisher.go charges Kaervek.
// Ward is not read here: it costs a payment, not life, and ward_cast.go,
// ward_activate.go and ward_targets.go price it.

// moveTargeting is what m targets, who controls the spell or ability that
// does it, and whether it is a spell. No targets for any other move.
func (st *state) moveTargeting(m legal.Move) (targets []targetRef, by string, spell bool) {
	switch m.Kind {
	case legal.KindCast:
		return decode[castParams](m.Params).Targets, st.me, true
	case legal.KindActivate:
		return decode[activateParams](m.Params).Targets, st.me, false
	case legal.KindChoice:
		cp := decode[choiceParams](m.Params)
		ch := st.choices[cp.ChoiceID]
		if ch == nil || ch.Kind != choicePickTarget || ch.PickTarget == nil {
			return nil, "", false
		}
		targets = cp.Targets
		if cp.Target != nil {
			targets = append(append([]targetRef(nil), targets...), *cp.Target)
		}
		by = st.me
		if ch.PickTarget.ChosenFor != "" {
			// #2055: the bot picks for a spell or ability of someone else.
			by = ch.PickTarget.ChosenFor
		}
		return targets, by, copyRetargetPrompt(ch)
	}
	return nil, "", false
}

// punishFirings is how many times permanent c's row tp fires for targets.
func (st *state) punishFirings(c *protocol.CardView, tp *protocol.TargetPunishView, targets []targetRef) int {
	n := 0
	for _, t := range targets {
		switch tp.Watches {
		case "":
			if t.Kind != "player" && t.ID == c.InstanceID {
				n++
			}
		case "your_dragons":
			if d := st.bf[t.ID]; t.Kind != "player" && d != nil && d.Controller == c.Controller && hasSubtypeWord(d, "dragon") {
				n++
			}
		case "you_or_your_permanents":
			// Once per spell or ability, however many it targets.
			if t.Kind == "player" && t.ID == c.Controller {
				return 1
			}
			if d := st.bf[t.ID]; t.Kind != "player" && d != nil && d.Controller == c.Controller {
				return 1
			}
		}
	}
	return n
}

// targetPunishLoss is the life m's targets' declared triggers take from the
// bot. Zero with the switch off.
func (p *Policy) targetPunishLoss(st *state, m legal.Move) int {
	if !p.cfg.PriceTargetPunishers || st.view == nil || st.myEval == nil || st.myEval.CantLoseLife {
		return 0
	}
	targets, by, spell := st.moveTargeting(m)
	if len(targets) == 0 {
		return 0
	}
	loss := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Unimplemented || c.PhasedOut {
			continue
		}
		foe := c.Controller != st.me && !st.mate(c.Controller)
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.TargetPunish == nil {
				continue
			}
			tp := r.Purpose.TargetPunish
			if tp.SpellsOnly && !spell {
				continue
			}
			if tp.OpponentsOnly && (by == c.Controller || st.sameTeam(by, c.Controller)) {
				continue
			}
			hit := false
			switch tp.Hits {
			case "targeter":
				hit = by == st.me
			case "each_opponent", "any_target":
				hit = foe
			case "controller":
				hit = c.Controller == st.me
			}
			if !hit {
				continue
			}
			per := tp.LifeLoss
			if !st.myEval.NoDamage {
				damage := tp.Damage
				if tp.DamageSourcePower {
					damage = max(c.Power, 0)
				}
				per += damage * st.damageToMeFactor()
			}
			if per > 0 {
				loss += per * st.punishFirings(c, tp, targets)
			}
		}
	}
	return loss
}

// punishedLife is the life the bot has once it has paid m's own costs,
// which it does before the triggers of its targets resolve.
func (st *state) punishedLife(m legal.Move) int {
	life := st.myLife()
	if m.Cost != nil {
		life -= m.Cost.Life
	}
	return life
}

// targetPunishLethal reports whether m's targets take the bot's last life.
func (p *Policy) targetPunishLethal(st *state, m legal.Move) bool {
	n := p.targetPunishLoss(st, m)
	return n > 0 && n >= st.punishedLife(m)
}

// chargeTargetPunish takes the life m's targets cost the bot off its price.
func (p *Policy) chargeTargetPunish(st *state, m legal.Move, v float64, reason string) (float64, string) {
	n := p.targetPunishLoss(st, m)
	if n <= 0 {
		return v, reason
	}
	life := st.punishedLife(m)
	if n >= life {
		return suicideValue, "declined: its target's trigger takes the bot's last life"
	}
	return v - st.w.LifeCostValue(life, n), reason + " (its target's trigger hits me)"
}
