package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_cast_pump.go is Config.AttackReadsCastPumps (#10067): a
// blocker that pumps itself when its controller casts an instant is
// priced pumped once.
//
// attackValueOf read a blocker at its printed stats, so Grumgully, the
// Generous 3/3 swung alone into Veyran, Voice of Duality 2/2 as
// "blockers can't profit" (game 3193006, round 5). Veyran's controller
// cast Cyclonic Rift after attackers were declared, magecraft fired
// twice, and a 4/4 Veyran blocked and killed the commander.
//
// The pump is public: the blocker's own printed trigger, a triggered
// row whose purpose fires on its controller's cast (you_cast) and
// declares a Pump of its own source, or the prowess keyword. Nobody's
// hand is read. The controller needs a card in hand and mana open, the
// same floor mayHoldPump uses, and the pump is counted once, times one
// more firing for each trigger doubler the controller has (Veyran's
// own InstantSorceryExtraTriggers). It is counted in full, not at
// attackTrickShare: the blocker's controller needs any instant, not a
// pump.

// castPumped is b pumped by its own cast triggers, when
// Config.AttackReadsCastPumps is on, b is def's and def has a card in
// hand and mana open; b itself otherwise.
func (p *Policy) castPumped(st *state, b *protocol.CardView, def *SeatEval) *protocol.CardView {
	if !p.cfg.AttackReadsCastPumps || b == nil || def == nil || b.Controller != def.ID {
		return b
	}
	if def.Hand <= 0 || st.openManaOf(def.ID) <= 0 {
		return b
	}
	pow, tough := castSelfPump(b)
	if pow == 0 && tough == 0 {
		return b
	}
	n := 1 + st.instantSorceryExtra(def.ID)
	up := *b
	up.Power += n * pow
	up.Toughness += n * tough
	return &up
}

// castSelfPump is what one instant its controller casts gives b: each
// you_cast row of b's that can fire on an instant and pumps b, and
// prowess.
func castSelfPump(b *protocol.CardView) (pow, tough int) {
	if b.Unimplemented {
		return 0, 0
	}
	for i := range b.AbilityRows {
		r := &b.AbilityRows[i]
		if !castEngineRow(r) || r.Purpose.Pump == nil || !castRowDoubled(r.Purpose) {
			continue
		}
		pow += r.Purpose.Pump.Power
		tough += r.Purpose.Pump.Toughness
	}
	if hasKeyword(b, "prowess") {
		pow++
		tough++
	}
	return pow, tough
}
