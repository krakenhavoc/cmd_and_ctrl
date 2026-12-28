package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// protection_sweep_damage.go — #8525 (Config.ProtectionStopsSweepDamage):
// protection prevents a damage sweep's damage.
//
// grantShare (grant_save.go) read protection as saving nothing from a
// sweep, since a sweep targets nothing. That is so for hexproof and
// shroud, and for protection against a destroy, exile or −N/−N sweep. But
// damage that would be dealt by a source with the stated quality is
// prevented (CR 702.16e), so protection from red keeps a creature
// through Blasphemous Act. Under an opponent's red Act at its commander,
// the bot passed with Mother of Runes untapped (the play judged90's seed
// 8990101 round 5 was missing, #8454).
//
// With the switch on, a protection grant saves a creature from the stack
// where every threat to it is damage (no destroy, exile, bounce or
// −N/−N), none of it unpreventable, from sources that share a colour: the
// one colour "the color of your choice" can name. The colour choice
// (biggestThreatOfColor) counts an opposing damage sweep of that colour
// by the best of the bot's creatures it would kill, as it counts a
// targeted item by what it targets.

// protectionStopsSweepDamage reports whether a protection grant in pump
// prevents all of threats t, a sweep's damage among them.
func (st *state) protectionStopsSweepDamage(t threats, pump *protocol.PumpView) bool {
	if pump == nil || !slices.Contains(pump.Keywords, "protection") || !t.sweep ||
		t.removal || t.minus > 0 || t.damage <= 0 || t.unpreventable || len(t.items) == 0 {
		return false
	}
	var common []string
	for n, i := range t.items {
		if i < 0 || i >= len(st.view.StackItems) {
			return false
		}
		it := &st.view.StackItems[i]
		src := st.stack[it.SourceCardID]
		if src == nil {
			src = st.bf[it.SourceCardID]
		}
		if src == nil || len(src.Colors) == 0 {
			return false
		}
		if n == 0 {
			common = slices.Clone(src.Colors)
			continue
		}
		common = slices.DeleteFunc(common, func(col string) bool { return !slices.Contains(src.Colors, col) })
	}
	return len(common) > 0
}

// damageSweepThreat is the most valuable of the bot's creatures that
// opposing spell item it, a sweep that deals preventable damage, would
// kill. ok is false for any other item.
func (st *state) damageSweepThreat(it *protocol.StackItemView) (float64, bool) {
	card := st.stack[it.SourceCardID]
	if it.Kind != "spell" || card == nil || it.DamageCantBePrevented || len(st.view.DamageCantBePrevented) > 0 {
		return 0, false
	}
	best, ok := 0.0, false
	for _, pv := range stackItemPurposes(card, it) {
		s := pv.Sweep
		if s == nil || s.How != "damage" {
			continue
		}
		n := s.Amount
		if s.AmountIsX {
			n = it.XValue
		}
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != st.me || !isCreature(c) || st.sweepRemoves(c, s, it.Controller, it.XValue) <= 0 ||
				!damageKills(card, c, st.sweepDamageTo(c, n)) {
				continue
			}
			best, ok = max(best, st.permanentValue(c)), true
		}
	}
	return best, ok
}
