package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// idle_pump.go is a self pump that only adds toughness, with nothing for
// the toughness to stop (Config.PriceIdlePumps, #3615).
//
// Basalt Gargoyle's "{R}: This creature gets +0/+1 until end of turn."
// declares the `pump` answer and nothing else, and no rule priced it
// short of the flat ActivateBase, so the bot spent every spare red on
// it: the baseline arena for #3615 logged 33 activations in four games,
// every one on an empty stack outside combat, 28 of them in its own
// postcombat main phase. Toughness until end of turn there stops
// nothing, and the same {R} held open answers a Lightning Bolt at the
// Gargoyle when one comes (answerSave prices that). So a toughness-only
// self pump is worth something only while its source is in combat with
// damage to come, or when the stack threatens it; anywhere else it waits
// for the stack, as a purely defensive row does (#4318). A pump that
// adds power or a keyword is an attack and keeps its price.

// idleToughnessPump reports whether activating row on src now is a
// toughness-only self pump with nothing to stop.
func (st *state) idleToughnessPump(src *protocol.CardView, row *protocol.ActivatedAbilityView, conf float64) bool {
	if src == nil || row == nil || src.Controller != st.me || !isCreature(src) || !toughnessOnlyPump(row.Purpose) {
		return false
	}
	if inCombat(src) && combatDamageToCome(st.step) {
		return false
	}
	_, threatened := st.threatsTo(src, conf)
	return !threatened
}

// toughnessOnlyPump reports whether a row's declared purpose is a self
// pump of toughness alone, declared as the `pump` answer and nothing
// else priced.
func toughnessOnlyPump(pv *protocol.PurposeView) bool {
	if pv == nil || pv.Pump == nil || pv.Answers == nil || len(*pv.Answers) == 0 {
		return false
	}
	// Nothing declared beside the pump and its answer.
	rest := *pv
	rest.Pump = nil
	if rest.Priced() {
		return false
	}
	pm := pv.Pump
	if pm.Toughness <= 0 || pm.Power != 0 || len(pm.Keywords) > 0 || pm.CantBeBlocked || pm.CantBlock {
		return false
	}
	for _, a := range *pv.Answers {
		if a != "pump" {
			return false
		}
	}
	return true
}

// combatDamageToCome reports whether combat damage is still to be dealt
// this combat from step.
func combatDamageToCome(step string) bool {
	switch step {
	case "begin_combat", "declare_attackers", "declare_blockers", "first_strike_damage":
		return true
	}
	return false
}
