package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fateful_hour.go is Config.FatefulHourSaves (#8286): a spell whose
// fateful hour stops the bot losing the game this turn, cast when it does.
//
// Courageous Resolve reads "Fateful hour — If you have 5 or less life, you
// can't lose life this turn, you can't lose the game this turn, and your
// opponents can't win the game this turn". Its Purpose declared the draw
// and the protection grant only, so it was priced as a cantrip: in data95's
// 24 games it was offered 95 times and cast 0. In seed 9595602, round 6,
// heuristic3 sat at 1 life after combat damage on an opponent's turn, with
// the spell in hand and the mana for it, passed it at +0.00, and died to a
// Walking Ballista ping that turn.
//
// The card now declares Purpose.CantLoseAtLife (5). With the switch on,
// on an opponent's turn at that life or less, the cast is worth
// shieldLethalSave when an opponent can still make the bot lose that life
// this turn:
//
//   - combat damage after blockers are declared that kills it
//     (combatDamageComing: its life, or one commander's damage);
//   - a loss on the stack aimed at it (stackLossAtMe, #7087), including
//     an activation whose source has left the battlefield, read off the
//     source's ability_rows (orphanRowLossAtMe): in 9595602 the
//     Ballista's last ping was on the stack and the Ballista in the
//     graveyard, where a card carries no activated_abilities;
//   - opponents' ping rows (a row that declares damage or life loss to a
//     player it can target and can be activated now: Walking Ballista's
//     counters, a tap pinger, a mana-paid row once) that reach its life.
//
// The spell draws a card, so the cast charges no card. With no such
// threat it keeps its ordinary price, and on the bot's own turn and above
// the life the clause names it is not read. A fateful hour of the bot's
// already on the stack, or a seat that already can't lose to life, saves
// nothing more.

// fatefulHourValue is the price of casting card as a fateful hour that
// keeps the bot in the game this turn; ok is false when that does not
// apply, and the cast keeps its ordinary price.
func (p *Policy) fatefulHourValue(st *state, card *protocol.CardView) (float64, string, bool) {
	if !p.cfg.FatefulHourSaves || card == nil || card.Purpose == nil || card.Purpose.CantLoseAtLife <= 0 ||
		isPermanentSpell(card) || st.myTurn || st.myEval == nil || st.myEval.CantLoseLife {
		return 0, "", false
	}
	life := st.myEval.Life
	if life <= 0 || life > card.Purpose.CantLoseAtLife || st.fatefulHourOnStack() {
		return 0, "", false
	}
	why := ""
	switch {
	case st.stackLossAtMe()+st.orphanRowLossAtMe() >= life:
		why = "a loss on the stack"
	case st.combatLethalComing():
		why = "lethal combat damage"
	case st.opponentPingReach() >= life:
		why = "an opponent's pings"
	default:
		return 0, "", false
	}
	return shieldLethalSave, "cast fateful hour: can't lose this turn, against " + why + " (#8286)", true
}

// fatefulHourSave reports whether cast m is a fateful hour that keeps the
// bot in the game this turn, so no hold for a later window delays it.
func (p *Policy) fatefulHourSave(st *state, m legal.Move) bool {
	if m.Kind != legal.KindCast || !p.cfg.FatefulHourSaves {
		return false
	}
	_, _, ok := p.fatefulHourValue(st, st.castCard(decode[castParams](m.Params)))
	return ok
}

// orphanRowLossAtMe is the damage and life loss opponents' activations on
// the stack aim at the bot when stackItemRow can't find their row: the
// source is off the battlefield, so the row is read from the source's
// ability_rows by its label.
func (st *state) orphanRowLossAtMe() int {
	loss := 0
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller == st.me || it.Kind != "activated" || it.Label == "" {
			continue
		}
		if _, row := st.stackItemRow(it); row != nil {
			continue
		}
		src := st.bf[it.SourceCardID]
		if src == nil {
			src = st.graveyard[it.SourceCardID]
		}
		if src == nil {
			continue
		}
		for j := range src.AbilityRows {
			r := &src.AbilityRows[j]
			if r.Kind != "activated" || r.Label != it.Label {
				continue
			}
			for _, ref := range it.Targets {
				if ref.Kind != "player" || !st.sameLife(ref.ID, st.me) {
					continue
				}
				if e := entryAtX(entryAt(r.Purpose, ref.Slot), it.XValue, false); e != nil {
					loss += max(e.Damage, 0) + max(e.LifeLoss, 0)
				}
			}
			break
		}
	}
	return loss
}

// combatLethalComing reports whether the combat damage coming at the bot,
// once blockers are declared, kills it.
func (st *state) combatLethalComing() bool {
	_, lethal := st.combatDamageComing()
	return lethal
}

// fatefulHourOnStack reports whether a spell of the bot's that declares
// CantLoseAtLife is already on the stack.
func (st *state) fatefulHourOnStack() bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me || it.Kind != "spell" {
			continue
		}
		if c := st.stack[it.SourceCardID]; c != nil && c.Purpose != nil && c.Purpose.CantLoseAtLife > 0 {
			return true
		}
	}
	return false
}

// opponentPingReach is the damage and life loss opponents' ping rows can
// deal the bot this turn from the board as it stands: each row that
// declares damage or life loss to a player target, times the activations
// its counters or tap allow (pingTimes), or once for a row paid with mana.
func (st *state) opponentPingReach() int {
	reach := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me || c.Unimplemented {
			continue
		}
		if e := st.evals[c.Controller]; e == nil || e.Eliminated {
			continue
		}
		for j := range c.ActivatedAbilities {
			row := &c.ActivatedAbilities[j]
			d := pingEntry(row)
			if d <= 0 {
				continue
			}
			n, _ := pingTimes(c, row)
			if n == 0 && manaPing(c, row) {
				n = 1
			}
			reach += d * n
		}
	}
	return reach
}

// manaPing reports whether row is a ping paid with mana (and at most a
// tap) that can be activated now: once, since the opponent's mana is not
// read.
func manaPing(c *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	if row.ManaCost == "" || row.LifeCost != 0 || row.EnergyCost != 0 || row.EnergyCostX || row.LoyaltyCost != nil ||
		row.SacrificeSelf || row.SacrificeLabel != "" || row.MillCost != 0 || row.Exhausted || row.OnceUsed ||
		row.CantActivate != "" || row.ConditionUnmet || row.TimingClosed || row.SorcerySpeed || row.CounterCostN > 0 {
		return false
	}
	return !row.TapCost || (!c.Tapped && !c.ActivationSick())
}
