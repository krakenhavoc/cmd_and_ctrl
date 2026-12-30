package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_pump_kill.go is Config.BlockPumpKills (#8565): a block that an
// instant pump in hand turns into a kill.
//
// blockSalvage's "saved by a spell in hand" (#7235) keeps a lost blocker
// for a card only when the block already kills the attacker, and nothing
// credited the kill a pump adds. So with Giant Growth and {G} open the
// bot kept its 2/2 home against a 3/3 at 40 life (bot199's audit), though
// the block and the pump make a 5/5 that kills the 3/3 and lives: a card
// for their creature, and the 3 damage stopped. Made to block, it did
// cast the Giant Growth afterwards, because combatGrantSave prices the
// pump's save; this prices the same plan before the block.
//
// With the switch on, a lone blocker the attacker would kill is priced
// as kept, and the attacker as killed (tradeKillValue less its death
// triggers' cost), less the card (Weights.Hand), when an instant in hand
// that the bot's open mana pays for, and that can target the blocker,
// gives a pump until end of turn under which the blocker kills the
// attacker and is not among its losses (gangKills and losses, so first
// strike, double strike and deathtouch are read as combat deals them).
// One spell saves one blocker, so none is counted on while a blocker
// already declared is losing its combat, as in handGrantSaves. A blocker
// that lives anyway is left out: after the block the cast side prices
// only a pump's save, so it would not cast the pump this counts on.

// pumpKillValue is what the kill a pump in hand makes of b's block of
// atk is worth: ok when such a pump exists.
func (p *Policy) pumpKillValue(st *state, atk, b *protocol.CardView) (float64, bool) {
	if !p.cfg.BlockPumpKills || st.seat == nil || atk == nil || b == nil {
		return 0, false
	}
	for _, c := range st.bfCards() {
		if c.Controller == st.me && c.BlockingTarget != "" {
			if _, _, dies := combatDeath(st, c); dies {
				return 0, false
			}
		}
	}
	var units []manaUnit
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if !instantSpeed(c) || c.CantCast != "" || c.Unimplemented || c.Purpose == nil || c.Purpose.Targets == nil || len(*c.Purpose.Targets) != 1 {
			continue
		}
		e := (*c.Purpose.Targets)[0]
		if e.UntilEndOfTurn != targetBenefit || e.Pump == nil || e.Pump.Power <= 0 {
			continue
		}
		if c.LegalTargets == nil || !slices.Contains(c.LegalTargets.Cards, b.InstanceID) {
			continue
		}
		if !pumpedBlockKills(st, atk, b, e.Pump) {
			continue
		}
		if units == nil {
			units = st.manaAvailable(p.manaModel(st))
		}
		if canPay(units, parseManaCost(c.ManaCost, 0)) {
			return p.tradeKillValue(st, atk) - p.attackerDeathCost(st, atk, true), true
		}
	}
	return 0, false
}

// pumpedBlockKills reports whether b, with pump applied, kills atk alone
// and lives.
func pumpedBlockKills(st *state, atk, b *protocol.CardView, pump *protocol.PumpView) bool {
	pumped := *b
	pumped.Power += pump.Power
	pumped.Toughness += pump.Toughness
	pumped.Abilities = append(slices.Clone(b.Abilities), pump.Keywords...)
	one := []*protocol.CardView{&pumped}
	return gangKills(atk, one) && len(st.losses(atk, one)) == 0
}
