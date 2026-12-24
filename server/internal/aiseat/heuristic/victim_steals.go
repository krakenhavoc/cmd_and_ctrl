package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// victim_steals.go is Config.PriceVictimSteals (#7810): a kill of one
// opposing creature is worth less by the creature its own death steals.
//
// Keiga, the Tide Star: "When Keiga dies, gain control of target
// creature." In bot58's games (#7810) the bot killed it twice with
// destroy removal, priced as a plain 5/5 flier, and twice its controller
// took a creature for good: Beast Within at Keiga (seed 580013, turn 9)
// handed seat 2 the bot's own Demolisher Spawn, and seat 2 won.
// victim_dies.go counted a victim's declared self_dies tokens only.
//
// With the switch on, a self_dies row that declares Steals is worth, to
// the victim's controller, the best creature on the battlefield it
// doesn't control (the victim itself is in the graveyard by then), at
// its board value. victimDiesValue takes that off the kill on the
// removal's scale, beside the tokens. An exile is no death and keeps
// its full price.

// selfDiesSteal is what c's own declared self_dies steals take for its
// controller when it dies: the best creature it doesn't control, once
// per such row. Zero with the switch off.
func (p *Policy) selfDiesSteal(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceVictimSteals || c == nil || c.Unimplemented {
		return 0
	}
	rows := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "self_dies" && r.Purpose.Steals {
			rows++
		}
	}
	if rows == 0 {
		return 0
	}
	var best float64
	for i := range st.view.Battlefield.Cards {
		x := &st.view.Battlefield.Cards[i]
		if x.InstanceID == c.InstanceID || x.Controller == c.Controller || !isCreature(x) {
			continue
		}
		best = max(best, st.w.permanentValue(x))
	}
	return float64(rows) * best
}
