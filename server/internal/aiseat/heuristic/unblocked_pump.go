package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// unblocked_pump.go is Config.PumpUnblockedAttackers (#7797, data65): a
// self power pump on the bot's own attacker that no creature blocks.
//
// Shivan Dragon's "{R}: This creature gets +1/+0 until end of turn."
// declares the `pump` answer and a self pump with no target. At instant
// speed the flat ActivateBase (0.50) never clears InstantThreshold, and
// spareCombatGrant (#4302) lowers the bar only for a pick, a target, or a
// team pump. So the row was offered in 197 windows of data65's 96
// Standard games and never used: with the Dragon unblocked after blocks
// and seven Mountains up against a seat at 7 life (seed 7965214, turn 8)
// the bot passed, and won a turn later.
//
// After blocks, while combat damage is still to come, each activation on
// an unblocked attacker of the bot's at a player is that much damage to
// the player. So it counts as a spare combat grant: it is taken with the
// mana the rest of the turn doesn't need. When the unblocked attackers'
// power plus what the bot's mana can add reaches the player's life, the
// mana kept for a later cast doesn't hold it back: the kill is now.

// unblockedSelfPump reports whether m activates an untargeted self pump
// that adds power to the bot's own attacker no creature blocks, at a
// player, after blocks with combat damage to come; and whether the
// pumps the bot's mana pays make that attack lethal.
func (p *Policy) unblockedSelfPump(st *state, m legal.Move) (ok, lethal bool) {
	if !p.cfg.PumpUnblockedAttackers || m.Kind != legal.KindActivate || !p.costsOnlyManaAndTaps(st, m) {
		return false, false
	}
	if st.step != "declare_blockers" || !st.myTurn {
		return false, false
	}
	cp := decode[activateParams](m.Params)
	if len(cp.Targets) > 0 {
		return false, false
	}
	src := st.bf[cp.SourceCardID]
	row := rowAt(src, cp.AbilityIndex)
	if src == nil || row == nil || row.Purpose == nil || row.Purpose.Pump == nil || row.Purpose.Pump.Power <= 0 {
		return false, false
	}
	if src.Controller != st.me || !isCreature(src) || row.TapCost {
		return false, false
	}
	def := st.seatByID(src.AttackingTarget)
	if def == nil || blockedNow(st, src) {
		return false, false
	}
	cost := st.manaSpentBy(m)
	if cost <= 0 {
		return true, false
	}
	swing := 0
	for _, c := range st.bfCards() {
		if c.Controller == st.me && c.AttackingTarget == def.ID && !blockedNow(st, c) {
			swing += max(c.Power, 0)
		}
	}
	return true, swing+row.Purpose.Pump.Power*(st.myMana/cost) >= def.Life
}

// blockedNow reports whether a creature blocks c.
func blockedNow(st *state, c *protocol.CardView) bool {
	for _, b := range st.bfCards() {
		if b.BlockingTarget == c.InstanceID {
			return true
		}
	}
	return false
}
